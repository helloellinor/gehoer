package main

// The page of a device that is behind the server, and what it does with
// play that the server does not have.

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// behindScript opens the page on a device that signed in long ago, plays
// or not, and sends. Its arguments: the server, the session, what the
// browser has, and "open" when the game is open meanwhile.
const behindScript = `
const [base, session, has, game] = args;
for (const [k, v] of Object.entries(JSON.parse(has))) kept.set(k, v);
kept.set("gehoer-okt", session);
const page = await import("./account.mjs");
if (game) dispatchEvent(new Event("gehoer-spel"));
await page.send();
const files = Object.fromEntries([...kept].filter(
  ([k]) => k.startsWith("/gehoer-lagra/")));
print({ files, behind: kept.has("gehoer-behind"),
  aside: [...kept.keys()].filter((k) => k.startsWith("gehoer-aside/"))
    .length });
`

type behindResult struct {
	Files  map[string]string `json:"files"`
	Behind bool              `json:"behind"`
	Aside  int               `json:"aside"`
}

func TestPageOnAnOldDevice(t *testing.T) {
	month := played(100, 0, "")
	laptop := played(40, 5, "laptop")
	for _, c := range []struct {
		name, game string
		has, want  map[string]string
		behind     bool
	}{
		{"only opened", "", played(40, 0, ""), month, false},
		{"the game is open", "open", played(40, 0, ""),
			played(40, 0, ""), true},
		{"has play of its own", "", laptop, laptop, true},
	} {
		x := newTester(t)
		session := x.codeAccount()
		x.keep(session, month)
		got := runPage[behindResult](t, behindScript, x.faulty().URL,
			session, asJSON(t, c.has), c.game)
		if got.Files[answersKey] != c.want[answersKey] ||
			got.Files[progressKey] != c.want[progressKey] {
			t.Errorf("%s: the wrong progress in the browser", c.name)
		}
		if got.Behind != c.behind {
			t.Errorf("%s: behind is %v", c.name, got.Behind)
		}
		if got.Aside != 0 {
			t.Errorf("%s: set aside what the server has", c.name)
		}
		if x.held(session)[answersKey] != month[answersKey] {
			t.Errorf("%s: the server's progress changed", c.name)
		}
	}
}

// asideScript plays, signs in to an account that has progress, and
// prints what became of the play. sent: the server had taken it before.
const asideScript = `
const [base, code, session, has, sent] = args;
for (const [k, v] of Object.entries(JSON.parse(has))) kept.set(k, v);
const page = await import("./account.mjs");
if (sent) {
  kept.set("gehoer-okt", session);
  await page.send();
  if (!await page.signOut()) throw new Error("still signed in");
}
await page.signInWithCode(code);
const aside = [...kept].filter(([k]) => k.startsWith("gehoer-aside/"))
  .map(([, v]) => JSON.parse(v).filer);
print({ aside, files: Object.fromEntries([...kept].filter(
  ([k]) => k.startsWith("/gehoer-lagra/"))) });
`

type asideResult struct {
	Aside []map[string]string `json:"aside"`
	Files map[string]string   `json:"files"`
}

// Signing in puts the account's progress in place. Play that no account
// has is not thrown away for it, and is not uploaded either: it may be
// another's.
func TestPageSetsUnsentPlayAside(t *testing.T) {
	account, guest := played(30, 0, ""), played(0, 7, "guest")
	for _, sent := range []string{"", "sent"} {
		x := newTester(t)
		made := x.oldAccount("")
		x.keep(made.Session, account)
		before := x.codeAccount()
		got := runPage[asideResult](t, asideScript, x.faulty().URL,
			made.Code, before, asJSON(t, guest), sent)
		if got.Files[answersKey] != account[answersKey] {
			t.Errorf("sent %q: not the account's progress", sent)
		}
		if sent != "" && len(got.Aside) != 0 {
			t.Error("set aside what the server has")
		}
		if sent == "" && (len(got.Aside) != 1 ||
			got.Aside[0][answersKey] != guest[answersKey] ||
			got.Aside[0][progressKey] != guest[progressKey]) {
			t.Errorf("the play is gone: %v", got.Aside)
		}
		if len(x.apart(made.Session)) != 0 {
			t.Error("it went to the account")
		}
	}
}

// sendTwiceScript sends from two places at once, as the clock and the
// closing of the page may, and plays between them.
const sendTwiceScript = `
const [base, session] = args;
kept.set("gehoer-okt", session).set(PROGRESS, '{"xp":10}');
const real = globalThis.fetch;
const begun = new Promise((begin) => {
	globalThis.fetch = (address, options) => {
		if ((options?.method ?? "GET") !== "GET") begin();
		return real(address, options);
	};
});
const page = await import("./account.mjs");
const first = page.send();
await begun; // with the play of before
kept.set(PROGRESS, '{"xp":20}');
await Promise.all([first, page.send(), page.send()]);
print(await held(session));
`

// oldServer is the server before guard.go: it keeps what it is sent. It
// is slow, and counts how many uploads there are at once.
type oldServer struct {
	sync.Mutex
	now, most, uploads int
	document           []byte
}

func (o *oldServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		o.Lock()
		defer o.Unlock()
		_, _ = w.Write(o.document)
		return
	}
	body, _ := io.ReadAll(r.Body)
	o.Lock()
	o.uploads++
	o.now++
	o.most = max(o.most, o.now)
	o.Unlock()
	time.Sleep(100 * time.Millisecond)
	o.Lock()
	o.now--
	o.document = body
	o.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func TestPageSendsOneAtATime(t *testing.T) {
	old := &oldServer{}
	web := httptest.NewServer(old)
	defer web.Close()
	got := runPage[string](t, sendTwiceScript, web.URL, "session")
	if got != `{"xp":20}` {
		t.Errorf("the server holds %s, want the last", got)
	}
	if old.most != 1 || old.uploads != 2 {
		t.Errorf("%d uploads, %d at once; want 2, 1", old.uploads,
			old.most)
	}
}
