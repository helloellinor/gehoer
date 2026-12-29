package main

// The page is closed before newer progress was put in place, or before the
// account's own had come. The server here is as it runs without -merge.
// Whatever comes first when the page is opened again, the account's
// progress stands, and every answer is in a place it can be had from.

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// visitScript is one visit to the page. Its arguments: the server, what
// the browser has kept, how the server fails, and the steps. It prints
// what the browser has when the page is closed, and each number shown.
const visitScript = gameScript + `
for (const [k, v] of Object.entries(JSON.parse(session))) kept.set(k, v);
await bad(has);
const page = await import("./account.mjs");
const shown = [];
// as the real game reads: what lies beside is joined, and saved
const join = () => {
  const beside = kept.get(PROGRESS + ".apart");
  if (beside) {
    mem.xp += JSON.parse(beside).xp;
    mem.stars += JSON.parse(beside).stars;
    kept.set(PROGRESS, JSON.stringify(mem));
    kept.delete(PROGRESS + ".apart");
    kept.delete(G + "kort.json.apart");
  }
  shown.push(mem.xp ?? 0);
};
n = +args[4]; // no two answers at the same time
for (const step of how.split(" ")) {
  const [what, value] = step.split(":");
  if (what === "game") { await begin(); join(); }
  if (what === "play") { play(+value); shown.push(mem.xp); }
  if (what === "points") { // rhythm and the like: no answer in a log
    mem.xp = (mem.xp ?? 0) + +value;
    kept.set(PROGRESS, JSON.stringify(mem));
    shown.push(mem.xp);
  }
  if (what === "came") {
    for (let i = 0; i < 30 && !came; i++) { page.send(); await sleep(10); }
  }
  if (what === "home") {
    for (let i = 0; i < 20; i++) {
      await sleep(3);
      if (rest()) join();
    }
  }
  if (what === "sent") { await page.send(); await page.send(); }
  if (what === "server") await bad(value);
  if (what === "signout") await page.signOut();
  if (what === "signin") { // the same account as before, or another
    await page.signInWithCode(value).catch(() => {});
  }
  if (what === "account") await page.accountInfo();
}
print({ kept: Object.fromEntries(kept), shown });
`

type visited struct {
	Kept  map[string]string `json:"kept"`
	Shown []int             `json:"shown"`
}

// browser is one, with what it keeps from visit to visit.
type browser struct {
	x    tester
	url  string
	kept map[string]string
}

var answersPlayed atomic.Int64

func (b *browser) visit(how, steps string) []int {
	b.x.t.Helper()
	b.x.s.hits = map[string][]time.Time{} // more visits than anyone's
	got := runPage[visited](b.x.t, visitScript, b.url, asJSON(b.x.t,
		b.kept), how, steps,
		strconv.FormatInt(answersPlayed.Add(100), 10))
	b.kept = got.Kept
	return got.Shown
}

// at is what the account has on the server now: its points, how many
// copies lie beside, and every answer in it and in them.
func (b *browser) at(session string) (xp, beside int, all map[string]bool) {
	b.x.t.Helper()
	held := b.x.held(session)
	all = linesHere(held)
	apart := b.x.apart(session)
	for _, files := range apart {
		maps.Copy(all, linesHere(files))
	}
	return gameHas(b.x.t, held).XP, len(apart), all
}

func signedIn(x tester, url, session string,
	files map[string]string) *browser {
	kept := maps.Clone(files)
	if kept == nil {
		kept = map[string]string{}
	}
	kept["gehoer-okt"] = session
	return &browser{x, url, kept}
}

// wants checks what the player was shown and what the server has.
func (b *browser) wants(what, session string, shown, want []int,
	xp, beside, answers int) {
	b.x.t.Helper()
	gotXP, gotBeside, all := b.at(session)
	if !slices.Equal(shown, want) || gotXP != xp ||
		gotBeside != beside || len(all) != answers {
		b.x.t.Errorf("%s: shown %v, want %v; the server has %d points, "+
			"%d beside, %d answers in all, want %d, %d, %d", what, shown,
			want, gotXP, gotBeside, len(all), xp, beside, answers)
	}
}

// Closed in a round while newer progress waits. This browser has 700
// points, and another device 300 more. It was in step at 700, so what it
// has won since goes on top of the account's, at the next visit.
func TestClosedInARound(t *testing.T) {
	for _, c := range []struct {
		order string
		shown []int
	}{
		{"game sent home sent", []int{720, 1020}},
		{"sent game sent", []int{1020}},
	} {
		x := newTester(t)
		url, session := x.bad().URL, x.codeAccount()
		x.keep(session, played(70, 0, ""))
		a := signedIn(x, url, session, played(70, 0, ""))
		a.visit("none", "sent")
		mine := played(70, 30, "other")
		x.keep(session, mine)
		other := signedIn(x, url, session, mine)

		a.wants("a round", session, a.visit("none",
			"game came play:20"), []int{700, 720}, 1000, 0, 100)
		a.wants("opened again", session, a.visit("none", c.order),
			c.shown, 1020, 0, 101)
		a.wants("the other", session, other.visit("none",
			"sent game sent"), []int{1020}, 1020, 0, 101)
	}
}

// inStep gives two browsers in step at 700 points.
func inStep(t *testing.T) (session string, a, b *browser) {
	t.Helper()
	x := newTester(t)
	url, session := x.bad().URL, x.codeAccount()
	x.keep(session, played(70, 0, ""))
	a = signedIn(x, url, session, played(70, 0, ""))
	b = signedIn(x, url, x.session(x.code(session)), played(70, 0, ""))
	a.visit("none", "account sent") // as every page asks for it
	b.visit("none", "account sent")
	return session, a, b
}

// A device that knows it is behind, and can't have the newer progress
// before a round is played. What it has goes on top when it can.
func TestBehindAndTheServerFails(t *testing.T) {
	for _, how := range badWays {
		if how == "silent" {
			continue // the same as gone, and it takes its time
		}
		t.Run(how, func(t *testing.T) {
			session, a, b := inStep(t)
			b.visit("none", "game play:300 sent")
			a.visit("none", "game came") // and closed
			a.wants(how, session, a.visit(how,
				"sent game sent play:20 sent server:none sent "+
					"home sent"), []int{700, 720, 1020},
				1020, 0, 72)
		})
	}
}

// Both have played before either has sent. The second is told that it
// lies beside, and lays its own on top of the account's.
func TestBothPlayedAtOnce(t *testing.T) {
	session, a, b := inStep(t)
	b.visit("none", "game play:300 points:40 sent")
	a.wants("the second", session, a.visit("none",
		"game play:20 points:50 sent home sent"),
		[]int{700, 720, 770, 1110}, 1110, 0, 72)
	a.wants("the first", session, b.visit("none", "sent game sent"),
		[]int{1110}, 1110, 0, 72)
}

// Signed out in the middle of it all, what the account can't show yet
// waits for it here, once.
func TestUnsentPlayAfterSigningOut(t *testing.T) {
	for _, steps := range []string{
		"server:gone game play:20 points:50 sent server:noprogress " +
			"signout",
		"game came server:gone play:20 points:50 server:noprogress " +
			"signout",
		"game came home server:gone play:20 points:50 sent " +
			"server:ended sent",
	} {
		session, a, b := inStep(t)
		code := a.x.code(session)
		b.visit("none", "game play:300 sent")
		a.visit("none", steps)
		if a.kept["gehoer-okt"] != "" {
			t.Fatal("still signed in")
		}
		a.visit("none", "game play:5") // a guest
		a.visit("none", "signin:"+code+" game sent home sent sent")
		a.wants(steps, a.kept["gehoer-okt"], nil, nil, 1070, 0, 72)
	}
}

// The page never says «saved» of play that the account can't show.
func TestLaidBesideIsNotSaved(t *testing.T) {
	x := newTester(t)
	url, session := x.bad().URL, x.codeAccount()
	x.keep(session, played(70, 30, "other"))
	// it never was in step, so nobody knows what is new here
	a := signedIn(x, url, session, played(70, 5, "own"))
	for range 2 {
		a.wants("beside", session, a.visit("none", "game sent home sent"),
			[]int{750}, 1000, 1, 105)
		if a.kept["gehoer-lagra-feil"] != "apart" ||
			a.kept["gehoer-lagra-tid"] != "" {
			t.Errorf("it says saved: %q, %q",
				a.kept["gehoer-lagra-feil"],
				a.kept["gehoer-lagra-tid"])
		}
	}
}

// An older server lays an upload beside, and says no word of it. The page
// thinks that it is in step. It finds out when the server is a newer one,
// and lays its own on top then.
func TestLaidBesideByAnOlderServer(t *testing.T) {
	session, a, b := inStep(t)
	a.visit("none", "game play:10 sent") // so the points have names
	b.visit("none", "sent home sent")
	a.visit("none", "game play:300 sent")
	b.visit("older", "game play:20 points:5 sent")
	b.visit("none", "game play:30 sent home sent sent")
	b.wants("then", session, b.visit("none", "game"), []int{1065},
		1065, 0, 74)
}

// An old page, whose points have no names, takes the place of what a
// browser has won. The two are then not in step, and the browser still
// says which points are its own. When the server begins to merge, each
// point is there once.
func TestNamesWhenNotInStep(t *testing.T) {
	session, a, _ := inStep(t)
	a.visit("none", "game play:20 sent")
	a.x.keep(session, played(70, 10, "old page")) // 800 points
	a.visit("none", "game play:30 sent home sent")
	a.visit("none", "sent")
	a.wants("behind", session, a.visit("none", "game play:100 sent"),
		[]int{750, 850}, 850, 1, 83)

	a.x.s.merge = true
	a.visit("none", "game play:5 sent home sent")
	a.wants("merged", session, a.visit("none", "game"), []int{955},
		955, 0, 84)
}

// An old page had an account with parts and played on. It could not say
// whose the new points were, so the server named them by the session. The
// new page finds them in the browser, and calls them the same.
func TestTheServersNameForPlay(t *testing.T) {
	x := newTester(t)
	x.s.merge = true
	url, session := x.bad().URL, x.codeAccount()
	files := played(70, 5, "own") // 750 points, 700 of them with a name
	past := pastName(files)
	files[earnedKey] = `{"parts":{"` + past + `":{"xp":700,"stars":0}}}`
	x.keep(session, files)
	a := signedIn(x, url, session, files)
	// the first of these goes as the old page's did: not in step yet
	a.visit("none", "game play:10 sent play:20 sent")

	parts := readEarned(x.held(session)[earnedKey]).Parts
	var named []string
	for name, part := range parts {
		kind, _, _ := strings.Cut(name, "-")
		named = append(named, fmt.Sprint(kind, " ", part.XP))
	}
	slices.Sort(named)
	if want := []string{"before 700", "page 60",
		"web 20"}; !slices.Equal(named, want) {
		t.Errorf("the parts are %v, want %v", named, want)
	}
}

// Three browsers and a server that fails now and then. In the end every
// point is there once, on them all, also those that no answer tells of.
func TestBrowsersAtRandom(t *testing.T) {
	browsersAtRandom(t, func(tester, int) {})
}

// browsersAtRandom calls before ahead of each visit, with its number.
func browsersAtRandom(t *testing.T, before func(x tester, visit int)) {
	seeds := uint64(4)
	if n, err := strconv.ParseUint(os.Getenv("SEEDS"), 10,
		64); err == nil {
		seeds = n
	}
	for seed := range seeds {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()
			session, a, b := inStep(t)
			code := a.x.code(session)
			c := signedIn(a.x, a.url, a.x.session(code), nil)
			c.kept["gehoer-ulesen"] = "1"
			all := []*browser{a, b, c}
			r := rand.New(rand.NewPCG(seed, 9))
			ways := []string{"none", "none", "503", "gone",
				"noprogress", "half", "lost"}
			middle := []string{"sent", "home", "came", "server:none",
				"server:503", "server:lost", "play", "play", "points"}
			sum, answers, told := 700, 70, ""
			for visit := range 10 {
				before(a.x, visit)
				steps := "game"
				if r.IntN(2) == 0 {
					steps = "sent game"
				}
				for range 1 + r.IntN(6) {
					step := middle[r.IntN(len(middle))]
					if step == "play" || step == "points" {
						n := 1 + r.IntN(90)
						sum += n
						if step == "play" {
							answers++
						}
						step += ":" + strconv.Itoa(n)
					}
					steps += " " + step
				}
				who, way := r.IntN(3), ways[r.IntN(len(ways))]
				if r.IntN(4) == 0 { // out and in again, at the way in
					steps = "sent signout signin:" + code + " " + steps
					way = []string{"none", "noprogress", "lost"}[r.IntN(3)]
				}
				told += fmt.Sprintf("%d %s: %s\n", who, way, steps)
				all[who].visit(way, steps)
			}
			for range 2 {
				for _, one := range all {
					got := one.visit("none", "sent game sent home sent sent")
					xp, beside, _ := one.at(one.kept["gehoer-okt"])
					told += fmt.Sprintln(got, xp, beside)
				}
			}
			for i, one := range all {
				got := one.visit("none", "game")
				one.wants(fmt.Sprintf("browser %d", i),
					one.kept["gehoer-okt"], got,
					[]int{sum}, sum, 0, answers)
			}
			if t.Failed() {
				t.Log("\n" + told)
			}
		})
	}
}

// Newly signed in, with a silent server, and played from nothing. What
// was won comes on top of the account's progress, whenever that comes.
func TestPlayedFromNothing(t *testing.T) {
	for _, c := range []struct {
		first, next string
		shown       []int // at the next visit
	}{
		{"game play:20", "game sent home sent", []int{20, 1020}},
		{"game play:20", "sent game sent", []int{1020}},
		// it comes in this visit, and the page is closed before home
		{"game play:20 server:none came", "game sent home sent",
			[]int{20, 1020}},
		// put in place, and closed before the game had joined them
		{"game play:20 server:none came home", "sent game sent",
			[]int{1020}},
	} {
		x := newTester(t)
		url, session := x.bad().URL, x.codeAccount()
		x.keep(session, played(100, 0, ""))
		a := signedIn(x, url, session, nil)
		a.kept["gehoer-ulesen"] = "1"
		a.visit("silent", c.first)
		// (on a slow machine the page has had time to send it)
		if xp, beside, _ := a.at(session); xp != 1000 && xp != 1020 ||
			beside != 0 {
			t.Errorf("%s: the server has %d, %d beside", c.first, xp,
				beside)
		}
		a.wants(c.first+", "+c.next, session, a.visit("none", c.next),
			c.shown, 1020, 0, 101)
		other := signedIn(x, url, session, played(100, 0, ""))
		a.wants("another device", session, other.visit("none",
			"sent game"), []int{1020}, 1020, 0, 101)
	}
}

// code gives the account of the session a new code to sign in with.
func (x tester) code(session string) string {
	return answer[map[string]string](x, x.do("POST",
		"/gehoer-lagring/byt-kode", session, nil))["kode"]
}

// session is one more session of the account with the code.
func (x tester) session(code string) string {
	return answer[map[string]string](x, x.do("POST",
		"/gehoer-lagring/kode", "", map[string]string{"kode": code}))["okt"]
}

// What was played before the account's progress came is the account's
// after signing out, or being signed out, too. It waits here for the
// account to be back; nobody else gets it, and it gets nobody else's.
func TestOwnPlayAfterSigningOut(t *testing.T) {
	t.Run("signed in anew at once", func(t *testing.T) {
		x := newTester(t)
		url, session := x.bad().URL, x.codeAccount()
		x.keep(session, played(100, 0, ""))
		mine := x.code(session)
		a := &browser{x, url, map[string]string{}}
		a.visit("noprogress", "signin:"+mine+" game play:20")
		a.wants("anew", session, a.visit("noprogress", "signin:"+mine+
			" server:none sent game home sent sent"), []int{1020},
			1020, 0, 101)
	})
	const slow = "noprogress" // it signs in, and no more
	for name, visits := range map[string][]string{
		"at once":             {"game play:20 server:noprogress signout"},
		"when it can be read": {"game play:20", "sent signout"},
		"read, and not opened": {"game play:20", "server:none sent",
			"signout"},
		"from another device": {"game play:20", "server:ended sent"},
		"the game was open":   {"game server:ended sent play:20"},
		"read in the game":    {"game play:20 server:none came signout"},
		"sent, and the answer lost": {"game play:20",
			"server:lost sent game sent server:ended sent"},
		"asked for the account": {"game play:20",
			"server:ended account"},
	} {
		t.Run(name, func(t *testing.T) {
			x := newTester(t)
			url, session := x.bad().URL, x.codeAccount()
			x.keep(session, played(100, 0, ""))
			mine := x.code(session)
			other := x.codeAccount()
			x.keep(other, played(50, 0, ""))
			theirs := x.code(other)
			a := &browser{x, url, played(0, 5, "guest")}
			visits[0] = "signin:" + mine + " " + visits[0]
			for _, steps := range visits {
				a.visit(slow, steps)
			}
			if a.kept["gehoer-okt"] != "" {
				t.Fatal("still signed in")
			}
			// someone else plays here, without an account and with one
			a.visit("none", "game play:30 play:30")
			got := a.visit("none", "signin:"+theirs+
				" game sent home sent signout")
			a.wants("the other account", other, got, []int{500},
				500, 0, 50)

			a.visit("none", "signin:"+mine+" game sent home sent sent")
			xp, beside, all := a.at(session)
			if xp != 1020 || beside != 0 || len(all) != 101 {
				t.Errorf("%d points, %d beside, %d answers; "+
					"want 1020, 0, 101", xp, beside, len(all))
			}
			for line := range all {
				if strings.Contains(line, "guest") {
					t.Error("the guest's play came along")
				}
			}
			// and once only
			got = a.visit("none", "game sent signout signin:"+mine+
				" game sent home sent")
			a.wants("once more", session, got,
				[]int{1020, 1020, 1020}, 1020, 0, 101)
			for k := range a.kept {
				if strings.HasSuffix(k, "-own") {
					t.Error("it waits here still")
				}
			}
		})
	}
}

// tabsScript opens the page in two tabs of one browser: two of the page's
// module, with one storage and one set of locks between them.
const tabsScript = gameScript + `
load(has);
kept.set("gehoer-okt", session);
const tab = async (name) => {
  const page = await import("./account.mjs?" + name);
  return { page, begin: globalThis.gehoerBegin,
    place: globalThis.gehoerPlace };
};
const A = await tab("a");
await A.begin();
await A.page.send();
await until(() => came);
const out = {};
if (how === "before") { // the other opens before this one rests
  const B = await tab("b");
  await B.begin();
  readSaved();
  out.placed = A.place();
  await sleep(50);
  out.placed ||= A.place();
  play(20); // in the other
  out.xp = JSON.parse(kept.get(PROGRESS)).xp;
}
if (how === "meanwhile") { // as this one is about to
  came = false;
  out.placed = A.place(); // asks
  await until(() => came);
  const B = await tab("b");
  let begun = false;
  const beginning = B.begin().then(() => { begun = true; readSaved(); });
  await sleep(20);
  out.waited = !begun;
  out.placed ||= A.place();
  await beginning;
  play(20);
  out.xp = JSON.parse(kept.get(PROGRESS)).xp;
}
if (how === "frozen") { // the tab that was to do it stands still
  came = false;
  A.place();
  await until(() => came);
  const B = await tab("b");
  const t = performance.now();
  await B.begin();
  out.took = performance.now() - t;
  out.placed = A.place();
}
print(out);
`

// Two tabs with the game: newer progress is never put in place under a
// game that has read the older, for its next save would hide what it won.
func TestPlacedWithTwoTabs(t *testing.T) {
	type result struct {
		Placed, Waited bool
		XP             int
		Took           float64
	}
	for how, want := range map[string]result{
		"before":    {XP: 720},
		"meanwhile": {Placed: true, Waited: true, XP: 1020},
		"frozen":    {},
	} {
		x := newTester(t)
		session := x.codeAccount()
		x.keep(session, played(100, 0, ""))
		got := runPage[result](t, tabsScript, x.bad().URL, session,
			asJSON(t, played(70, 0, "")), how)
		if got.Took > 2500 {
			t.Errorf("%s: the other waited %.0f ms", how, got.Took)
		}
		got.Took = 0
		if got != want {
			t.Errorf("%s: %+v, want %+v", how, got, want)
		}
	}
}

// A new code whose answer never came: the old one may be dead, so the
// page shows neither.
func TestNewCodeWithoutAnAnswer(t *testing.T) {
	for how, want := range map[string]string{"gone": "", "503": "old"} {
		x := newTester(t)
		got := runPage[string](t, `
kept.set("gehoer-okt", "s").set("gehoer-kode", "old");
await fetch("/bad/" + args[1]);
const page = await import("./account.mjs");
await page.replaceCode().catch(() => {});
print(page.accountCode() ?? "");
`, x.bad().URL, how)
		if got != want {
			t.Errorf("%s: the code shown is %q, want %q", how, got, want)
		}
	}
}

// As the page is put away it tries once, however long it was to wait,
// but never before the time the server itself has given, be that in
// seconds or as a date.
func TestSentAsThePageIsPutAway(t *testing.T) {
	soon := time.Now().Add(10 * time.Minute).UTC().Format(http.TimeFormat)
	for _, c := range []struct {
		after string
		want  int
	}{{"", 1}, {"600", 0}, {soon, 0}} {
		got := runPage[int](t, `
kept.set("gehoer-okt", "s").set(PROGRESS, '{"xp":10}');
let asked = 0, change;
document.addEventListener = (_, f) => { change = f; };
globalThis.fetch = async (path) => {
  if (path.includes("/framgang")) asked++;
  return new Response("no", { status: 503,
    headers: args[1] ? { "Retry-After": args[1] } : {} });
};
const page = await import("./account.mjs");
for (let i = 0; i < 8; i++) await page.send();
await sleep(20);
const before = asked;
document.hidden = true;
change();
change(); // twice in a moment is once
await sleep(50);
print(asked - before);
`, "http://x", c.after)
		if got != c.want {
			t.Errorf("Retry-After %q: %d tries, want %d", c.after, got,
				c.want)
		}
	}
}
