package main

// What a stranger, or one who has the lost phone, may try against the
// apps' sign-in. Each of these once worked.

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Proofs and codes that wait for other accounts, however many, keep nobody
// from signing out a lost phone.
func TestStrangersFillNothing(t *testing.T) {
	x := newTester(t)
	code, session := x.player()
	phone := x.app(code)
	later := time.Now().Add(proofLasts)
	for i := range 5000 {
		who := fmt.Sprint("stranger-number-", i)
		x.s.proofs[who] = proof{who, later}
		x.s.appCodes[who] = &appCode{until: later,
			appSession: appSession{Account: who}}
	}
	x.app(code)
	if w := x.proving("POST", "devices/end-others", x.proof(code),
		session, ""); w.Code != 204 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if x.reads(phone) != 401 {
		t.Error("the lost phone is signed in still")
	}
}

// One account has only so many, and the newest are those that work.
func TestFewWaitForAnAccount(t *testing.T) {
	x := newTester(t)
	code, _ := x.player()
	otherCode, _ := x.player()
	other, otherOnce := x.proof(otherCode), x.yes(otherCode)
	var proofs, codes []string
	for range mostWaiting + 3 {
		codes = append(codes, x.yes(code))
	}
	for range mostWaiting + 3 {
		proofs = append(proofs, x.proof(code))
	}
	for i := range proofs {
		want := []int{401, 400}
		if i >= 3 {
			want = []int{200, 200}
		}
		x.s.hits = map[string][]time.Time{}
		w := x.proving("GET", "devices", proofs[i], "", "")
		if w.Code != want[0] {
			t.Errorf("proof %d: %d", i, w.Code)
		}
		if w := x.trade(codes[i], verifier); w.Code != want[1] {
			t.Errorf("code %d: %d", i, w.Code)
		}
	}
	if x.proving("GET", "devices", other, "", "").Code != 200 ||
		x.trade(otherOnce, verifier).Code != 200 {
		t.Error("they took another account's")
	}
}

// One network with IPv6 has more addresses than can be counted, and is
// still one.
func TestSignInTooOftenFromOneNetwork(t *testing.T) {
	x := newTester(t)
	last := 0
	for i := range signInsPerMin + 1 {
		last = x.from(fmt.Sprintf("2001:db8:1:2::%x", i+1), "POST",
			"app/proof", "")
	}
	if last != 429 {
		t.Errorf("the last one: %d", last)
	}
	if c := x.from("2001:db8:1:3::1", "POST", "app/proof",
		""); c == 429 {
		t.Error("the next network has to wait too")
	}
}

// While all others are being signed out no proof turns into a code: it
// would be neither where they look first nor where they look next.
func TestNoCodeWhileOthersEnd(t *testing.T) {
	x := newTester(t)
	code, _ := x.player()
	proof := x.proof(code)
	x.s.signingIn.Lock()
	answer := make(chan *httptest.ResponseRecorder)
	go func() {
		answer <- x.proving("POST", "app/allow", proof, "",
			yesTo("mac", "Lost Mac", 50123))
	}()
	select {
	case w := <-answer:
		t.Errorf("it was answered meanwhile: %d", w.Code)
		x.s.signingIn.Unlock()
		return
	case <-time.After(100 * time.Millisecond):
	}
	x.s.mu.Lock()
	if _, ok := x.s.proofs[hashName(proof)]; !ok {
		t.Error("the proof is gone, and there is no code")
	}
	x.s.mu.Unlock()
	x.s.signingIn.Unlock()
	if w := <-answer; w.Code != 200 {
		t.Errorf("afterwards: %d %s", w.Code, w.Body)
	}
}

// askingScript runs the page with a device's name in its address, and
// prints the name that it shows.
const askingScript = `
const [name] = process.argv.slice(2);
const make = (tag) => ({ tag, children: [],
  append(...c) { this.children.push(...c); },
  replaceChildren(...c) { this.children = c; } });
const page = make("page");
globalThis.document = { documentElement: {}, createElement: make,
  getElementById: () => page };
globalThis.window = globalThis;
globalThis.history = { replaceState() {} };
globalThis.location = { pathname: "/gehoer-lagring/app/sign-in",
  hash: "#" + new URLSearchParams({ app: "mac", port: "50123",
    challenge: "c", state: "s", device: name }) };
await import("./page.mjs");
const names = [];
const find = (e) => {
  if (e.tag === "b") names.push(e.children.join(""));
  for (const c of e.children ?? []) find(c);
};
find(page);
console.log(JSON.stringify(names));
`

// The page shows the name as the server will keep it, for that is what the
// player says yes to.
func TestPageShowsTheNameClean(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node to run the page's script")
	}
	page, err := os.ReadFile("apppage/page.js")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	run := filepath.Join(dir, "run.mjs")
	for path, text := range map[string]string{
		filepath.Join(dir, "page.mjs"): string(page),
		run:                            askingScript,
	} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"Anna's Mac", " two\n lines\t",
		"a\u202eb\u200bc\u2066d\ufeffe", "a\u0085b\u00a0c\u2028d",
		strings.Repeat("å", 50), strings.Repeat("🎹", 50),
		"<b>x</b>", "\u200b", "音楽 e\u0301"} {
		out, err := exec.Command(node, run, name).CombinedOutput()
		var shown []string
		if err == nil {
			err = json.Unmarshal(out, &shown)
		}
		if err != nil {
			t.Fatalf("%q: %v\n%s", name, err, out)
		}
		if want := deviceName(name); len(shown) != 1 ||
			shown[0] != want {
			t.Errorf("%q is shown as %q, and kept as %q", name,
				shown, want)
		}
	}
}
