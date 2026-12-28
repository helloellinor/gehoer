package main

// The page is closed before newer progress was put in place, or before the
// account's own had come. The server here is as it runs without -merge.
// Whatever comes first when the page is opened again, the account's
// progress stands, and every answer is in a place it can be had from.

import (
	"maps"
	"slices"
	"strconv"
	"strings"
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
  if (what === "came") await until(() => { page.send(); return came; });
  if (what === "home") { await sleep(30); if (rest()) join(); }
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

var answersPlayed int

func (b *browser) visit(how, steps string) []int {
	b.x.t.Helper()
	b.x.s.hits = map[string][]time.Time{} // more visits than anyone's
	got := runPage[visited](b.x.t, visitScript, b.url, asJSON(b.x.t,
		b.kept), how, steps, strconv.Itoa(answersPlayed))
	answersPlayed += 10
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
// points, and another device 300 more. The two have then gone each their
// way, as devices do that play at once: the one with the most stands, the
// other lies beside, and each device shows its own until -merge.
func TestClosedInARound(t *testing.T) {
	for _, order := range []string{
		"game sent home sent", // Spel is pressed at once
		"sent game home sent", // the page has asked before
	} {
		x := newTester(t)
		url, session := x.bad().URL, x.codeAccount()
		mine := played(70, 30, "other")
		x.keep(session, mine)
		a := signedIn(x, url, session, played(70, 0, ""))
		other := signedIn(x, url, session, mine)

		a.wants("a round", session, a.visit("none",
			"game came play:20"), []int{700, 720}, 1000, 0, 100)
		a.wants("opened again", session, a.visit("none", order),
			[]int{720}, 1000, 1, 101)
		a.wants("the other", session, other.visit("none", order),
			[]int{1000}, 1000, 1, 101)
		third := signedIn(x, url, session, nil)
		third.kept["gehoer-ulesen"] = "1"
		a.wants("a new one", session, third.visit("none",
			"sent game"), []int{1000}, 1000, 1, 101)
		// past the other: now that one lies beside, whole
		a.wants("much play", session, a.visit("none",
			"game play:300 sent"), []int{720, 1020}, 1020, 1, 102)
		a.wants("the other", session, other.visit("none", order),
			[]int{1000}, 1020, 1, 102)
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
		if xp, beside, _ := a.at(session); xp != 1000 || beside != 0 {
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
