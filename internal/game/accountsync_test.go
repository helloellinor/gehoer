package game

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/menus"
)

// testAccount is an account that answers what the test says, when it
// says. All the progress here is made up.
type testAccount struct {
	id    string
	asked chan []byte
	reply chan drill.Reply
	fails chan error
}

func (a *testAccount) ID() string     { return a.id }
func (a *testAccount) Device() string { return "test" }

func (a *testAccount) Exchange(document []byte) (drill.Reply, error) {
	a.asked <- document
	select {
	case r := <-a.reply:
		return r, nil
	case err := <-a.fails:
		return drill.Reply{}, err
	}
}

func newTestAccount(id string) *testAccount {
	return &testAccount{id: id, asked: make(chan []byte, 9),
		reply: make(chan drill.Reply, 9), fails: make(chan error, 9)}
}

// signedInGame is a game at home, signed in to *now, with 10 points.
func signedInGame(t *testing.T, now *drill.Account) *Game {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	drill.BuildShapes()
	was, wasAway := platform, windowAway
	t.Cleanup(func() { platform, windowAway = was, wasAway })
	platform = Platform{Account: func() drill.Account { return *now }}
	windowAway = func() bool { return false }

	g := new(Game).wire()
	g.Tongue = localization.Nynorsk
	g.Progress, g.Cards = drill.LoadProgress(), drill.LoadCards()
	g.Progress.XP = 10
	g.Progress.Save()
	return g
}

// frames runs the account's part of some frames, until done.
func (g *Game) syncUntil(t *testing.T, what string, done func() bool) {
	t.Helper()
	for range 500 {
		g.syncAccount()
		if done() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("never came: %s", what)
}

func (a *testAccount) wantAsked(t *testing.T, g *Game, n int) {
	t.Helper()
	answered := len(a.reply)+len(a.fails) > 0
	// the question is asked on another thread, which may be slow to
	// begin; then some frames more, in which none may come
	for range 2500 {
		g.syncAccount()
		if len(a.asked) >= n {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	// an answer that lies ready is let come, however slow the machine
	for i := 0; answered && g.syncing.under != nil && i < 2500; i++ {
		time.Sleep(2 * time.Millisecond)
		g.syncAccount()
	}
	for range 20 {
		g.syncAccount()
		time.Sleep(time.Millisecond)
	}
	if len(a.asked) != n {
		t.Fatalf("asked %d times, want %d", len(a.asked), n)
	}
}

// documentWith is an account's, with so many points: the 10 from before,
// those won here, and the rest from a phone.
func documentWith(xp, here int) drill.Reply {
	parts := fmt.Sprintf(`{\"parts\":{\"before\":{\"xp\":10},`+
		`\"test\":{\"xp\":%d},\"phone\":{\"xp\":%d}}}`,
		here, xp-10-here)
	return drill.Reply{Newer: fmt.Appendf(nil, `{"versjon":1,"filer":{`+
		`"/gehoer-lagra/gehoer/framgang.json":"{\"xp\":%d}",`+
		`"/gehoer-lagra/gehoer/earned.json":"%s"}}`, xp, parts)}
}

// The answer comes in the middle of a round, and waits until it is over.
// What was played in the round is sent before anything is replaced.
func TestTakenInBetweenRounds(t *testing.T) {
	a := newTestAccount("anna")
	var now drill.Account = a
	g := signedInGame(t, &now)
	a.wantAsked(t, g, 1) // as the game starts
	<-a.asked

	g.Screen = commons.ScreenExercise
	a.reply <- documentWith(50, 0)
	g.syncUntil(t, "the answer", func() bool {
		return g.syncing.fresh != nil
	})
	a.wantAsked(t, g, 0)
	if g.Progress.XP != 10 {
		t.Fatal("the points changed in the middle of a round")
	}
	g.Progress.XP = 15
	g.Progress.Save()
	g.Screen = commons.ScreenHome
	g.syncUntil(t, "a new question", func() bool {
		return len(a.asked) == 1
	})
	if g.Progress.XP != 15 {
		t.Fatalf("%d points: what was played was replaced",
			g.Progress.XP)
	}
	version := g.Progress.Version()
	a.reply <- documentWith(55, 5)
	g.syncUntil(t, "55 points", func() bool {
		return g.Progress.XP == 55
	})
	if g.Progress.Version() == version {
		t.Error("the screens are not told")
	}
	<-a.asked
	a.wantAsked(t, g, 0) // and no more until the next round
}

// stopClock is a clock for the account that goes only when it is told to.
func stopClock(t *testing.T) (pass func(time.Duration)) {
	t.Helper()
	at := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	syncNow = func() time.Time { return at }
	t.Cleanup(func() { syncNow = time.Now })
	return func(d time.Duration) { at = at.Add(d) }
}

// Without net the game goes on, and rounds are played and kept. It asks
// again by itself, after longer and longer, and not after each round.
func TestNoNetIsQuiet(t *testing.T) {
	pass := stopClock(t)
	a := newTestAccount("anna")
	var now drill.Account = a
	g := signedInGame(t, &now)
	for round := range 12 {
		a.wantAsked(t, g, 1)
		<-a.asked
		a.fails <- errors.New("no net")
		g.syncUntil(t, "no answer", func() bool {
			return g.syncing.under == nil
		})
		if g.Progress.XP != 10+round {
			t.Fatalf("%d points", g.Progress.XP)
		}
		g.Screen = commons.ScreenExercise
		g.syncAccount()
		g.Progress.XP++
		g.Progress.Save()
		g.Screen = commons.ScreenHome
		gap := min(latest, soonest<<round)
		pass(gap/2 - time.Second)
		a.wantAsked(t, g, 0)
		pass(gap + time.Second)
	}
}

// What the server asks for is kept to, also by one who leaves; and two
// devices are not back at the same moment.
func TestBusyServerIsLeftAlone(t *testing.T) {
	pass := stopClock(t)
	a := newTestAccount("anna")
	var now drill.Account = a
	g := signedInGame(t, &now)
	a.wantAsked(t, g, 1)
	<-a.asked
	a.fails <- &drill.BusyError{For: 5 * time.Minute}
	g.syncUntil(t, "no answer", func() bool {
		return g.syncing.under == nil
	})
	turn := func(want int) {
		t.Helper()
		away := !windowAway()
		windowAway = func() bool { return away }
		a.wantAsked(t, g, want)
	}
	turn(0)
	pass(5*time.Minute - time.Second)
	turn(0)
	g.syncLeaving()
	a.wantAsked(t, g, 0)
	pass(time.Second)
	turn(1)

	times := map[time.Time]bool{}
	for range 20 {
		var l retry
		l.failed(nil)
		times[l.notBefore] = true
	}
	if len(times) < 15 {
		t.Errorf("%d devices of 20 come back apart", len(times))
	}
}

// Turned to something else and back again: asked both times.
func TestAskedWhenLeftAndBack(t *testing.T) {
	a := newTestAccount("anna")
	var now drill.Account = a
	g := signedInGame(t, &now)
	a.reply <- drill.Reply{}
	a.wantAsked(t, g, 1)
	for i, away := range []bool{true, false} {
		windowAway = func() bool { return away }
		a.reply <- drill.Reply{}
		a.wantAsked(t, g, 2+i)
	}
}

// Where the game stands still when the player leaves, all is sent as they
// go, in the middle of a round too, and after what is under way. No frame
// comes meanwhile. Back again, what came is put in place, and it asks.
func TestSentOnLeaving(t *testing.T) {
	a := newTestAccount("anna")
	var now drill.Account = a
	g := signedInGame(t, &now)
	var leave func()
	platform.OnLeave = func(call func()) { leave = call }
	g.startSync()
	a.wantAsked(t, g, 1)
	<-a.asked

	g.Screen = commons.ScreenExercise
	g.Progress.XP = 12
	g.Progress.Save()
	leave()
	a.reply <- drill.Reply{} // to the one from before
	select {
	case d := <-a.asked:
		if !strings.Contains(string(d), `\"xp\": 12`) {
			t.Errorf("sent on leaving: %s", d)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("nothing is sent on leaving")
	}
	a.reply <- documentWith(50, 2)

	g.Screen = commons.ScreenHome
	g.syncUntil(t, "50 points", func() bool {
		return g.Progress.XP == 50
	})
	a.wantAsked(t, g, 1)
}

// An account that has signed this device out is not asked again, and the
// player keeps the progress and plays on.
func TestSignedOutElsewhere(t *testing.T) {
	a := newTestAccount("anna")
	var now drill.Account = a
	g := signedInGame(t, &now)
	a.fails <- drill.ErrSignedOut
	a.wantAsked(t, g, 1)
	g.Screen = commons.ScreenExercise
	g.syncAccount()
	g.Screen = commons.ScreenHome
	a.wantAsked(t, g, 1)
	now = nil // and signed out here
	a.wantAsked(t, g, 1)
	if g.Progress.XP != 10 {
		t.Errorf("%d points", g.Progress.XP)
	}
}

// What is played here is refused: the account's row says so, the time
// stands, and nothing more is sent in vain until an hour has gone or the
// player presses the row.
func TestRefusedShowsInItsRow(t *testing.T) {
	a := newTestAccount("anna")
	var now drill.Account = a
	g := signedInGame(t, &now)
	g.startSync()
	state := func() menus.AccountState {
		s, there := g.settingsPage.Account()
		if !there {
			t.Fatal("no account")
		}
		return s
	}
	a.reply <- drill.Reply{}
	a.wantAsked(t, g, 1)
	synced := state().Synced
	if synced.IsZero() || state().Refused {
		t.Fatalf("in step: %+v", state())
	}

	round := func() {
		g.Screen = commons.ScreenExercise
		g.syncAccount()
		g.Screen = commons.ScreenHome
	}
	round()
	a.fails <- fmt.Errorf("%w: 413", drill.ErrRefused)
	a.wantAsked(t, g, 2)
	if !state().Refused || !state().Synced.Equal(synced) {
		t.Errorf("refused: %+v", state())
	}
	round()
	a.wantAsked(t, g, 2)

	g.syncAgain()
	a.wantAsked(t, g, 3)
	if !state().Refused {
		t.Error("said to be taken before it was")
	}
	a.reply <- drill.Reply{}
	g.syncUntil(t, "taken", func() bool { return !state().Refused })

	// no net is no refusal
	round()
	a.fails <- errors.New("no net")
	a.wantAsked(t, g, 4)
	if state().Refused {
		t.Error("without net it is said to be refused")
	}
}

// Another signs in while an answer for the first is on its way. It is
// thrown away, and each has their own progress.
func TestAnotherSignsIn(t *testing.T) {
	a, b := newTestAccount("anna"), newTestAccount("bo")
	var now drill.Account = a
	g := signedInGame(t, &now)
	a.wantAsked(t, g, 1)
	now = b
	b.wantAsked(t, g, 0) // the first is still under way
	a.reply <- documentWith(99, 0)
	g.syncUntil(t, "bo", func() bool { return len(b.asked) == 1 })
	if g.Progress.XP != 0 {
		t.Errorf("bo has %d points", g.Progress.XP)
	}
	b.reply <- drill.Reply{}
	now = a
	g.syncUntil(t, "anna", func() bool { return len(a.asked) == 2 })
	if g.Progress.XP != 10 {
		t.Errorf("anna has %d points", g.Progress.XP)
	}
}

// Files from another device's backup: what was there as the game started
// is the other's, and what is won after is this device's own, also before
// it has its name. Until then the account is not asked.
func TestBegunFromABackup(t *testing.T) {
	a := newTestAccount("anna")
	var now drill.Account = a
	g := signedInGame(t, &now)
	dir, err := drill.SavedSync()
	if err != nil {
		t.Fatal(err)
	}
	config, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	parts := filepath.Join(config, "gehoer", drill.EarnedFile)
	err = os.WriteFile(parts, []byte(
		`{"here":"old","parts":{"old":{"xp":7}}}`), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	slow := make(chan struct{})
	platform.Device = func() (string, error) {
		<-slow
		return a.Device(), nil
	}
	g.begin()
	g.Progress.XP = 15 // from 10
	g.Progress.Save()
	a.wantAsked(t, g, 0)
	close(slow)
	a.wantAsked(t, g, 1)
	if sent := string(<-a.asked); !strings.Contains(sent, `{\"here\":`+
		`\"test\",\"parts\":{\"old\":{\"xp\":10,\"stars\":0},`+
		`\"test\":{\"xp\":5,\"stars\":0}}}`) {
		t.Errorf("sent %s", sent)
	}
	a.reply <- drill.Reply{}
	g.syncUntil(t, "the answer", func() bool {
		return !dir.Synced("anna").IsZero()
	})
}

// Without the hook nothing is written that was not before.
func TestSwitchedOff(t *testing.T) {
	var none drill.Account
	g := signedInGame(t, &none)
	platform.Account = nil
	g.startSync()
	g.syncAccount()
	platform.Account = func() drill.Account { return none }
	g.startSync()
	g.syncAccount()
	g.syncLeaving()
	dir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	all, _ := filepath.Glob(filepath.Join(dir, "gehoer", "*"))
	if len(all) != 1 {
		t.Errorf("saved: %v, want framgang.json alone", all)
	}
}

// The account's row: signed out it signs in, and signed in it asks at once
// and says «Logg ut» for a while, in which one more press signs out.
func TestAccountRowPressed(t *testing.T) {
	a := newTestAccount("anna")
	var now drill.Account
	g := signedInGame(t, &now)
	in, out := 0, 0
	platform.SignIn = func(code string) {
		if code == "nn" {
			in++
		}
	}
	platform.SignOut = func() { out++; now = nil }
	g.startSync()
	state := func() menus.AccountState {
		s, there := g.settingsPage.Account()
		if !there {
			t.Fatal("no row")
		}
		return s
	}
	g.syncAccount()
	if !state().SignedOut || state().Refused {
		t.Errorf("before: %+v", state())
	}
	g.accountPressed()
	if in != 1 {
		t.Fatal("the row does not sign in")
	}
	now = a
	a.reply <- drill.Reply{}
	a.wantAsked(t, g, 1)
	g.accountPressed()
	g.accountPressed() // a double tap
	if out != 0 || !state().Leaving {
		t.Errorf("signed out %d, %+v", out, state())
	}
	a.reply <- drill.Reply{}
	a.wantAsked(t, g, 2)
	g.syncing.leaving = time.Now().Add(-leavingShows)
	if state().Leaving {
		t.Error("it says «Logg ut» for ever")
	}
	g.accountPressed() // shown anew, and not signed out
	if out != 0 {
		t.Error("signed out by a press long after")
	}
	a.reply <- drill.Reply{}
	a.wantAsked(t, g, 3)
	g.syncing.leaving = time.Now().Add(-leavingAfter)
	g.accountPressed()
	g.syncAccount()
	if out != 1 || !state().SignedOut || state().Leaving {
		t.Errorf("signed out %d, %+v", out, state())
	}
}

// Signed out elsewhere, the row is red and signs in; and when the same
// player has signed in anew, the account is asked again.
func TestSignsInAnew(t *testing.T) {
	a, again := newTestAccount("anna"), newTestAccount("anna")
	var now drill.Account = a
	g := signedInGame(t, &now)
	in := 0
	platform.SignIn = func(string) { in++ }
	a.fails <- drill.ErrSignedOut
	a.wantAsked(t, g, 1)
	if s, _ := g.accountState(); !s.SignedOut || !s.Refused {
		t.Errorf("signed out elsewhere: %+v", s)
	}
	g.accountPressed()
	if in != 1 {
		t.Error("the row does not sign in")
	}
	now = again
	again.reply <- drill.Reply{}
	again.wantAsked(t, g, 1)
	if s, _ := g.accountState(); s.SignedOut || s.Refused {
		t.Errorf("signed in anew: %+v", s)
	}
}
