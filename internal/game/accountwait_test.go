package game

import (
	"testing"
	"time"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
)

// The game never waits for the account, however long its server or the
// place where the secrets are kept takes to answer: not as it starts, not
// in a round, not when the player leaves, and not when the row is pressed.
func TestNoFrameWaits(t *testing.T) {
	a := newTestAccount("anna") // and it says nothing
	var now drill.Account = a
	g := signedInGame(t, &now)
	named := make(chan struct{})
	platform.Device = func() (string, error) {
		<-named
		return a.Device(), nil
	}
	quick := func(what string, do func()) {
		t.Helper()
		begun := time.Now()
		do()
		// a frame is 16 ms, and a busy machine may stop for some more
		if d := time.Since(begun); d > 500*time.Millisecond {
			t.Errorf("%s: %v", what, d)
		}
	}
	round := func(what string) {
		t.Helper()
		g.Screen = commons.ScreenExercise
		for range 60 {
			quick(what, g.syncAccount)
			g.Progress.XP++
			quick(what+", saving", func() { g.Progress.Save() })
		}
		g.Screen = commons.ScreenHome
		quick(what+", then home", g.syncAccount)
		quick(what+", leaving", g.syncLeaving)
		quick(what+", the row", g.accountPressed)
	}
	quick("the start", g.startSync)
	quick("the name", g.begin)
	round("without a name")
	a.wantAsked(t, g, 0)
	close(named)
	a.wantAsked(t, g, 1)
	round("without an answer")
	if g.Progress.XP != 130 {
		t.Errorf("%d points, want 130", g.Progress.XP)
	}
	if kept := drill.LoadProgress(); kept.XP != 130 {
		t.Errorf("%d points are kept, want 130", kept.XP)
	}
}

// An answer that is no progress changes nothing here, and it is asked
// again by itself.
func TestRubbishChangesNothing(t *testing.T) {
	pass := stopClock(t)
	a := newTestAccount("anna")
	var now drill.Account = a
	g := signedInGame(t, &now)
	for _, newer := range []string{"<html>", "{}", "null", "[1]", `"x"`,
		string(documentWith(50, 0).Newer[:60])} {
		a.wantAsked(t, g, 1)
		<-a.asked
		a.reply <- drill.Reply{Newer: []byte(newer)}
		g.syncUntil(t, "the end of "+newer, func() bool {
			return g.syncing.under == nil && g.syncing.fresh == nil
		})
		if kept := drill.LoadProgress(); g.Progress.XP != 10 ||
			kept.XP != 10 {
			t.Fatalf("%s: %d points, %d kept", newer, g.Progress.XP,
				kept.XP)
		}
		pass(2 * latest)
	}
	a.wantAsked(t, g, 1)
	<-a.asked
	a.reply <- documentWith(50, 0)
	g.syncUntil(t, "50 points", func() bool {
		return g.Progress.XP == 50
	})
}
