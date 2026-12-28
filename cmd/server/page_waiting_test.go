package main

// The server is for keeping the progress, and never for playing: however
// it fails, the game begins at once, and what is played meanwhile is
// there when the account's progress comes.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gehoer/internal/drill"
)

// bad is a server with its accounts, that fails as told by /bad/<how>.
func (x tester) bad() *httptest.Server {
	var how atomic.Value
	how.Store("none")
	mux := http.NewServeMux()
	mux.HandleFunc("/bad/{how}", func(_ http.ResponseWriter,
		r *http.Request) {
		how.Store(r.PathValue("how"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch how := how.Load(); how {
		case "none":
			x.s.ServeHTTP(w, r)
		case "silent":
			select {
			case <-r.Context().Done():
			case <-time.After(20 * time.Second):
			}
		case "half":
			w.Header().Set("Content-Length", "1000")
			_, _ = w.Write([]byte(`{"filer":{"/g`))
		case "rubbish":
			_, _ = w.Write([]byte("<html>no</html>"))
		case "gone":
			panic(http.ErrAbortHandler)
		case "noprogress":
			if strings.HasSuffix(r.URL.Path, "/framgang") {
				http.Error(w, "no", http.StatusServiceUnavailable)
				return
			}
			x.s.ServeHTTP(w, r)
		case "lost": // the progress is taken, and the answer lost
			if r.Method == http.MethodPut {
				x.s.ServeHTTP(httptest.NewRecorder(), r)
				panic(http.ErrAbortHandler)
			}
			x.s.ServeHTTP(w, r)
		case "older": // it keeps an upload beside, and does not say so
			if r.Method != http.MethodPut {
				x.s.ServeHTTP(w, r)
				return
			}
			x.s.ServeHTTP(httptest.NewRecorder(), r)
			w.WriteHeader(http.StatusNoContent)
		case "ended": // signed out from another device
			http.Error(w, "sign in", http.StatusUnauthorized)
		default:
			w.Header().Set("Retry-After", "7")
			http.Error(w, "no", map[any]int{"413": 413, "429": 429,
				"500": 500, "503": 503}[how])
		}
	})
	web := httptest.NewServer(mux)
	x.t.Cleanup(web.Close)
	return web
}

var badWays = []string{"silent", "half", "rubbish", "gone", "413", "429",
	"500", "503"}

// gameScript stands before the scripts where a game is played. The game
// is as the real one: it reads what is saved as it begins, saves over it,
// and lets the page put something in place only where it rests.
const gameScript = `
const G = "/gehoer-lagra/gehoer/", LOG = G + "svar.jsonl";
const [base, session, has, how] = args;
const load = (has) => {
  for (const [k, v] of Object.entries(JSON.parse(has))) kept.set(k, v);
};
const bad = (how) => net(base + "/bad/" + how);
const files = () => Object.fromEntries([...kept].filter(
  ([k]) => k.startsWith("/gehoer-lagra/")));
const aside = () => [...kept].filter(([k]) =>
  k.startsWith("gehoer-aside/")).map(([, v]) => JSON.parse(v))
  .filter((d) => !d.konto).map((d) => d.filer);
let came = false, mem;
globalThis.Module = { _gehoer_saved_came: () => { came = true; } };
const readSaved = () => {
  mem = JSON.parse(kept.get(PROGRESS) ?? "{}");
};
const begin = async () => {
  const t = performance.now();
  await globalThis.gehoerBegin();
  readSaved();
  return performance.now() - t;
};
let n = 0;
const play = (xp) => {
  mem.xp = (mem.xp ?? 0) + xp;
  kept.set(PROGRESS, JSON.stringify(mem));
  kept.set(LOG, (kept.get(LOG) ?? "") + JSON.stringify({
    time: "2026-12-20T10:00:0" + n++ + "Z", shape: 7, chosen: 7,
    who: "now" }) + "\n");
};
// rest is a frame at home: true when something was put in place. The
// real game joins what lies beside as it reads (drill, twogames.go)
const rest = () => {
  if (!came) return false;
  came = false;
  if (!globalThis.gehoerPlace()) return false;
  readSaved();
  return true;
};
const until = async (what) => {
  for (let i = 0; i < 400 && !await what(); i++) await sleep(10);
};
`

type waited struct {
	Took   float64             `json:"took"`
	Early  map[string]string   `json:"early"`
	Files  map[string]string   `json:"files"`
	Aside  []map[string]string `json:"aside"`
	Unread bool                `json:"unread"`
	In     bool                `json:"in"`
}

// gameHas is what the game has after it has read files: what lies beside
// joined in (twogames.go).
func gameHas(t *testing.T, files map[string]string) drill.Progress {
	t.Helper()
	var p, beside drill.Progress
	if err := json.Unmarshal([]byte(files[progressKey]), &p); err != nil {
		t.Fatal(err)
	}
	if text := files[progressKey+".apart"]; text != "" {
		if err := json.Unmarshal([]byte(text), &beside); err != nil {
			t.Fatal(err)
		}
		p.XP, p.Stars = p.XP+beside.XP, p.Stars+beside.Stars
	}
	return p
}

// justSignedIn plays while the account's progress can't be had, and a
// little more when it can.
const justSignedIn = gameScript + `
load(has);
kept.set("gehoer-okt", session).set("gehoer-ulesen", "1");
await bad(how);
const page = await import("./account.mjs");
const took = await begin();
play(20);
page.send();
await sleep(50);
const early = files(), signedIn = kept.has("gehoer-okt");
await bad("none");
if (how !== "silent") {
  await until(() => { page.send(); return came; });
  play(30); // in a round when it comes
  await until(rest);
}
print({ took, early, files: files(), aside: aside(), in: signedIn,
  unread: kept.has("gehoer-ulesen") });
`

// Play after signing in is the account's, however late its progress
// comes; what was in the browser before may be another's, and is not.
func TestPlayBeforeTheProgressCame(t *testing.T) {
	account, guest := played(30, 0, ""), played(0, 7, "guest")
	for _, how := range badWays {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			x := newTester(t)
			logged(t)
			session := x.codeAccount()
			x.keep(session, account)
			got := runPage[waited](t, justSignedIn, x.bad().URL,
				session, asJSON(t, guest), how)
			if got.Took > 500 {
				t.Errorf("the game waited %.0f ms", got.Took)
			}
			if !got.In {
				t.Error("signed out by a fault")
			}
			if p := gameHas(t, got.Early); p.XP != 20 {
				t.Errorf("%d points at first, want 20", p.XP)
			}
			if len(got.Aside) != 1 ||
				got.Aside[0][answersKey] != guest[answersKey] {
				t.Errorf("the guest's play is gone: %v", got.Aside)
			}
			if how == "silent" {
				return // still waiting for its answer
			}
			if got.Unread {
				t.Fatal("the progress never came")
			}
			if p := gameHas(t, got.Files); p.XP != 350 {
				t.Errorf("%d points at last, want 350", p.XP)
			}
			all := linesHere(got.Files)
			if len(all) != 32 || strings.Contains(
				got.Files[answersKey], "guest") {
				t.Errorf("%d answers at last, want 32", len(all))
			}
		})
	}
}

func linesHere(files map[string]string) map[string]bool {
	all, _ := linesOf(files[answersKey])
	return all
}

// behindInRound has newer progress come while a round is on.
const behindInRound = gameScript + `
load(has);
kept.set("gehoer-okt", session);
const page = await import("./account.mjs");
const took = await begin();
await until(() => { page.send(); return came; });
const before = JSON.stringify(files());
play(20);
play(20);
const early = files();
await page.send(); // nothing goes while it waits to be put in place
await until(rest);
const now = files();
// the game joins them, and saves
const p = JSON.parse(now[PROGRESS]);
const beside = JSON.parse(now[PROGRESS + ".apart"] ?? '{"xp":0}');
kept.set(PROGRESS, JSON.stringify({ ...p, xp: p.xp + beside.xp }));
kept.delete(PROGRESS + ".apart");
kept.delete(G + "kort.json.apart");
await page.send();
print({ took, early, files: now, aside: aside(), in: true,
  unread: kept.has("gehoer-behind") });
`

// Newer progress from another device never changes a round. At rest it
// is put in place, with the round on top, and the server has it all.
func TestNewerProgressInARound(t *testing.T) {
	x := newTester(t)
	session := x.codeAccount()
	x.keep(session, played(100, 0, ""))
	got := runPage[waited](t, behindInRound, x.bad().URL, session,
		asJSON(t, played(40, 0, "")))
	if p := gameHas(t, got.Early); p.XP != 440 {
		t.Errorf("%d points in the round, want 440", p.XP)
	}
	if p := gameHas(t, got.Files); p.XP != 1040 || got.Unread {
		t.Errorf("%d points after it, want 1040; behind %v", p.XP,
			got.Unread)
	}
	held := x.held(session)
	if n, p := len(linesHere(held)), gameHas(t, held); n != 102 ||
		p.XP != 1040 || len(x.apart(session)) != 0 {
		t.Errorf("the server has %d answers, %d points, %d beside",
			n, p.XP, len(x.apart(session)))
	}
}

// leftScript opens the page with what an earlier visit left: it was played
// before the progress had come. Now that comes before the game begins.
const leftScript = gameScript + `
mem = {};
play(20);
kept.set("gehoer-okt", session).set("gehoer-ulesen", "1")
  .set("gehoer-own-play", "1");
const page = await import("./account.mjs");
await until(() => !kept.has("gehoer-ulesen"));
await page.send();
print({ took: 0, early: {}, files: files(), aside: aside(), in: true,
  unread: false });
`

func TestPlayOfAnEarlierVisit(t *testing.T) {
	x := newTester(t)
	logged(t)
	session := x.codeAccount()
	x.keep(session, played(30, 0, ""))
	got := runPage[waited](t, leftScript, x.bad().URL, session)
	if p := gameHas(t, got.Files); p.XP != 320 ||
		len(linesHere(got.Files)) != 31 || len(got.Aside) != 0 {
		t.Errorf("%d points, %d answers, %d aside; want 320, 31, 0",
			p.XP, len(linesHere(got.Files)), len(got.Aside))
	}
	// what lies beside is one browser's to join, and no other's
	for name := range x.held(session) {
		if strings.HasSuffix(name, ".apart") {
			t.Errorf("%s went to the server", name)
		}
	}
}

// retryScript counts how often the page asks a server that fails, with
// a clock of its own: hours go by at once.
const retryScript = `
const [base, session, after] = args;
kept.set("gehoer-okt", session).set(PROGRESS, '{"xp":10}');
let now = 1e12, limited = 0;
// at once, so the page is done with an answer before the clock moves on,
// on a slow machine too
crypto.subtle.digest = async () => new ArrayBuffer(32);
const asked = [], ticks = [];
Date.now = () => now;
globalThis.setInterval = (f, ms) => { ticks.push([f, ms]); return 0; };
globalThis.fetch = async (path, init) => {
  if (init?.signal) limited++;
  if (path.endsWith("/framgang")) asked.push(now);
  return new Response("no", { status: 503,
    headers: after ? { "Retry-After": after } : {} });
};
const page = await import("./account.mjs");
await page.send();
const all = asked.length;
for (let i = 0; i < 3 * 180; i++) { // three hours
  now += 20000;
  for (const [f] of ticks) f();
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
}
await page.accountInfo();
await page.classes().catch(() => {});
await page.signOut();
print({ gaps: asked.slice(all).map((t, i) =>
  (t - asked[all - 1 + i]) / 1000), limited });
`

type retries struct {
	Gaps    []float64 `json:"gaps"`
	Limited int       `json:"limited"`
}

// Each try comes later than the last, up to a cap, and never at the same
// time in all browsers.
func TestRetriesSpreadOut(t *testing.T) {
	a := runPage[retries](t, retryScript, "http://x", "s", "")
	b := runPage[retries](t, retryScript, "http://x", "s", "")
	if n := len(a.Gaps); n < 6 || n > 25 {
		t.Fatalf("%d tries in three hours: %v", n, a.Gaps)
	}
	if last := a.Gaps[len(a.Gaps)-1]; last < 600 || last > 2800 {
		t.Errorf("the last gap is %.0f s", last)
	}
	if asJSON(t, a.Gaps) == asJSON(t, b.Gaps) {
		t.Error("two browsers ask at the same times")
	}
	// one asked for by the server is waited out
	c := runPage[retries](t, retryScript, "http://x", "s", "600")
	for _, gap := range c.Gaps {
		if gap < 600 {
			t.Errorf("asked again after %.0f s, told 600", gap)
		}
	}
}

// The account's progress may be more than the browser has room for. It is
// large then, so it is not fetched over and over; what is here stays as it
// is, and the page does not say that it is saved.
func TestNoRoomForTheAccount(t *testing.T) {
	const script = `
const [, state] = args;
let now = 1e12, asked = [], ticks = [];
Date.now = () => now;
globalThis.setInterval = (f) => { ticks.push(f); return 0; };
const put = localStorage.setItem;
localStorage.setItem = (k, v) => {
  let size = String(v).length;
  for (const [name, text] of kept) if (name !== k) size += text.length;
  if (size > 5000) throw new Error("full");
  put(k, v);
};
kept.set("gehoer-okt", "s").set(PROGRESS, '{"xp":10}');
for (const [k, v] of Object.entries(JSON.parse(state))) kept.set(k, v);
const log = PROGRESS.replace("framgang.json", "svar.jsonl");
globalThis.fetch = async (path, init) => {
  if (!path.includes("/framgang")) return new Response("{}");
  if (init?.method === "PUT") return new Response('{"newer":true}');
  asked.push(now);
  return new Response(JSON.stringify({ versjon: 1, filer: {
    [PROGRESS]: '{"xp":50}', [log]: '{"n":1}\n'.repeat(2000) } }));
};
const page = await import("./account.mjs");
for (let i = 0; i < 3 * 180; i++) { // three hours
  now += 20000;
  for (const f of ticks) f();
  for (let j = 0; j < 20; j++) await new Promise(setImmediate);
}
print({ asked: asked.length, xp: JSON.parse(kept.get(PROGRESS)).xp,
  failing: page.failing() });
`
	for name, state := range map[string]string{
		"behind": `{"gehoer-behind":"1","gehoer-in-step":"{\"xp\":10,` +
			`\"stars\":0,\"logs\":{},\"part\":null,\"parts\":{}}"}`,
		"just signed in": `{"gehoer-ulesen":"1"}`,
		"played before it came": `{"gehoer-ulesen":"1",` +
			`"gehoer-own-play":"1"}`,
	} {
		got := runPage[struct {
			Asked   int
			XP      int
			Failing bool
		}](t, script, "http://x", state)
		if got.Asked < 5 || got.Asked > 25 || got.XP != 10 ||
			!got.Failing {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

// While one request hangs, the page's timer goes on. What it asks for
// meanwhile must not come one after the other when the request has failed.
func TestNothingQueuesBehindAHangingRequest(t *testing.T) {
	asked := runPage[int](t, `
kept.set("gehoer-okt", "s").set(PROGRESS, '{"xp":10}');
let asked = 0, give, tick;
globalThis.setInterval = (f) => { tick = f; return 0; };
globalThis.fetch = (path) => path.endsWith("/framgang")
  ? (asked++, new Promise((_, no) => { give = no; }))
  : Promise.reject(new Error("no"));
const rest = async () => {
  for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 1));
};
const page = await import("./account.mjs");
page.send();
await rest();
for (let i = 0; i < 6; i++) tick();
await rest();
give(new Error("time is up"));
await rest();
print(asked);
`)
	if asked != 1 {
		t.Errorf("%d requests, one after the other", asked)
	}
}
