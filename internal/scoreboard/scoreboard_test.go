package scoreboard

import (
	"slices"
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/praise"
)

// play plays the board for some seconds, sixty frames in each, and gives
// all it told: the new ranks and the closing lines.
func play(b *Board, from, seconds float64) (ranks, lines []string) {
	for i := range int(seconds * 60) {
		e := b.Tick(from + float64(i)/60)
		if e.NewRank != "" {
			ranks = append(ranks, e.NewRank)
		}
		lines = append(lines, e.Closing...)
	}
	return ranks, lines
}

// boardOf is the board of the game, for a player with xp points.
func boardOf(t *testing.T, xp int) *Board {
	was := control.TapsFrom // Show sets it
	t.Cleanup(func() { control.TapsFrom = was })
	return &Board{State: &commons.State{
		Screen:   commons.ScreenGameOver,
		Progress: &drill.Progress{XP: xp},
	}}
}

// Tick tells of a new rank once, by the name of the highest one reached,
// however many ranks the bar passes on its way; and gives the closing
// lines once.
func TestTickTellsOnce(t *testing.T) {
	top, _, _ := praise.RankOf(5000)
	if top < 2 {
		t.Fatalf("5000 points give rank %d: none passed by", top)
	}
	closing := []string{"Godt forsøk!", "Ein gong til?"}
	for _, c := range []struct {
		what      string
		start, xp int
		want      []string
	}{
		{"several ranks", 0, 5000, []string{praise.RankName(top)}},
		{"no new rank", 4999, 5000, nil},
		{"no points", 5000, 5000, nil},
	} {
		b := boardOf(t, c.xp)
		b.Show(Result{XPStart: c.start}, 10)
		ranks, lines := play(b, 10, 6)
		if !slices.Equal(ranks, c.want) {
			t.Errorf("%s: ranks %q, want %q", c.what, ranks,
				c.want)
		}
		if !slices.Equal(lines, closing) {
			t.Errorf("%s: closed with %q", c.what, lines)
		}
	}
}

// A new run shown on the same board is told of anew.
func TestShowStartsAgain(t *testing.T) {
	b := boardOf(t, 5000)
	for _, now := range []float64{10, 100} {
		b.Show(Result{Run: praise.Run{Record: true}}, now)
		ranks, lines := play(b, now, 6)
		if len(ranks) != 1 || len(lines) != 1 {
			t.Errorf("shown at %v: %q and %q, want one of each",
				now, ranks, lines)
		}
	}
}

// Nothing is told before its time: the rank waits for the bar, and the
// closing lines till all has counted.
func TestTickWaits(t *testing.T) {
	b := boardOf(t, 5000)
	b.Show(Result{}, 10)
	ranks, lines := play(b, 10, rankFrom)
	if ranks != nil || lines != nil {
		t.Errorf("as the score counts: %q, %q", ranks, lines)
	}
	if _, lines := play(b, 10+rankFrom, 1.5); lines != nil {
		t.Errorf("as the bar fills: %q", lines)
	}
}

// keys is a Frame with every key down.
type keys struct{}

func (keys) Enter() bool       { return true }
func (keys) Escape() bool      { return true }
func (keys) KeyHit(int32) bool { return true }

// A key meant for the last question chooses nothing on the board.
func TestUpdateGuarded(t *testing.T) {
	b := boardOf(t, 0)
	b.Frame = keys{}
	b.Show(Result{}, 10)
	if c := b.Update(10 + guard/2); c != Stay {
		t.Errorf("chose %v while no key is taken", c)
	}
	if c := b.Update(10 + 2*guard); c != GoHome {
		t.Errorf("esc gives %v, want GoHome", c)
	}
}
