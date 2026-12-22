package main

// Gehør's own page against the server: web/account.js as it is, run by
// node, with a localStorage of its own.

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
)

// signOutScript signs out once and prints what the page is left with.
// Its arguments: the server's address and the session.
const signOutScript = `
const [base, session] = process.argv.slice(2);
const kept = new Map([["gehoer-okt", session], ["gehoer-kode", "k"]]);
globalThis.localStorage = {
  getItem: (k) => kept.get(k) ?? null,
  setItem: (k, v) => kept.set(k, String(v)),
  removeItem: (k) => kept.delete(k),
  key: (i) => [...kept.keys()][i],
  get length() { return kept.size; },
};
globalThis.location = { hostname: "gehoer.example.org",
  protocol: "https:" };
globalThis.document = { addEventListener() {} };
const net = globalThis.fetch;
let asked = 0;
globalThis.fetch = (path, init) => {
  if (path.endsWith("/logg-ut")) asked++;
  return net(base + path, init);
};
const page = await import("./account.mjs");
const done = await page.signOut();
console.log(JSON.stringify({ done, asked, code: kept.has("gehoer-kode"),
  session: kept.get("gehoer-okt") === session }));
process.exit(0);
`

// pageLeft is what signOutScript prints: what signOut gave, how many
// times it asked the server, and whether session and code are kept.
type pageLeft struct {
	Done    any  `json:"done"`
	Asked   int  `json:"asked"`
	Session bool `json:"session"`
	Code    bool `json:"code"`
}

// pageSignOut runs signOutScript.
func pageSignOut(t *testing.T, server, session string) (got pageLeft) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node to run the page's script")
	}
	source, err := os.ReadFile("../../web/account.js")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	run := filepath.Join(dir, "run.mjs")
	for path, text := range map[string]string{
		filepath.Join(dir, "account.mjs"): string(source),
		run:                               signOutScript,
	} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, err := exec.Command(node, run, server, session).CombinedOutput()
	if err == nil {
		err = json.Unmarshal(out, &got)
	}
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return got
}

// The page forgets the session only when the server says 204, that it is
// over. It asks twice at most, and else keeps the session and says so.
func TestPageSignOut(t *testing.T) {
	signedIn := pageLeft{false, 2, true, true}
	for _, c := range []struct {
		name  string
		fails int32 // how many deletes fail
		says  int   // answered to logg-ut in the server's place, or 0
		want  pageLeft
		konto int // the session, asked for afterwards
	}{
		{"it works", 0, 0, pageLeft{true, 1, false, false}, 401},
		{"it fails once", 1, 0, pageLeft{true, 2, false, false}, 401},
		{"it fails", 99, 0, signedIn, 200},
		{"200 is no 204", 0, 200, signedIn, 200},
	} {
		x := newTester(t)
		logged(t)
		session := x.codeAccount()
		var tries atomic.Int32
		x.s.remove = func(path string) error {
			if tries.Add(1) <= c.fails {
				return errors.New("disk trouble")
			}
			return os.Remove(path)
		}
		mux := http.NewServeMux()
		mux.Handle("/", x.s)
		if c.says != 0 {
			mux.HandleFunc("/gehoer-lagring/logg-ut", func(
				w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(c.says)
			})
		}
		web := httptest.NewServer(mux)
		got := pageSignOut(t, web.URL, session)
		web.Close()
		if got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
		w := x.do("GET", "/gehoer-lagring/konto", session, nil)
		x.wantStatus(c.name+", konto then", w, c.konto)
	}
}
