package game

import (
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
)

// The ladder starts with two intervals and ends with all twelve.
func TestBlitzLadder(t *testing.T) {
	if n := len(blitzChoices(0)); n != 2 {
		t.Fatalf("level 1 has %d intervals, want 2", n)
	}
	last := blitzChoices(len(blitzLadder) - 1)
	if len(last) != 12 {
		t.Fatalf("last step has %d intervals, want 12", len(last))
	}
	for i, s := range last {
		if s != i {
			t.Fatalf("interval %d missing or doubled: %v", i, last)
		}
	}
}

// Every interval of the game stays within two ledger lines under and
// over the staff, in both clefs, and reaches both ends (Sak 176).
func TestBlitzRoots(t *testing.T) {
	drill.BuildShapes()
	for i, sh := range drill.Shapes[drill.KindInterval] {
		for _, shift := range []int{0, gamut.BassShift} {
			first, span := blitzRoots(sh, shift)
			low := gamut.StaffPos(first + shift)
			high := gamut.StaffPos(first + span - 1 +
				sh.Steps[0] + shift)
			// -4 is two ledger lines under, 12 two over
			if low != -4 || high != 12 {
				t.Errorf("interval %d, shift %d: from %d to %d",
					i, shift, low, high)
			}
		}
	}
}

// The game mixes early: up alone at level 1, down from level 2, the
// bass clef from level 3, together from level 4 (Sak 176).
func TestBlitzMix(t *testing.T) {
	seen := func(level int) (styles [drill.StyleCount]bool, bass bool) {
		for asked := 0; asked < 300; asked++ {
			styles[blitzStyle(level, asked)] = true
			bass = bass || blitzBass(level)
		}
		return
	}
	want := []struct {
		down, bass, together bool
	}{{}, {down: true}, {down: true, bass: true},
		{down: true, bass: true, together: true}}
	for level, w := range want {
		s, bass := seen(level)
		ok := s[drill.StyleUp] && s[drill.StyleDown] == w.down &&
			s[drill.StyleTogether] == w.together && bass == w.bass
		if !ok {
			t.Errorf("level %d: styles %v, bass %v",
				level+1, s, bass)
		}
	}
	if s, _ := seen(len(blitzLadder) + 1); !s[drill.StyleTogether] {
		t.Error("the last levels have no intervals together")
	}
}

// The head start: the levels more than headStartLevels below the best
// pass quickly; a new player, or one near level 1, has none.
func TestInHeadStart(t *testing.T) {
	const best = 12 // level 12 reached, from 1
	full := best - 1 - headStartLevels
	for level := range full {
		if !inHeadStart(level, best) {
			t.Errorf("level %d (from 0) should be in the head start",
				level)
		}
	}
	if inHeadStart(full, best) {
		t.Errorf("level %d (from 0) should be played in full", full)
	}
	for _, b := range []int{0, 1, headStartLevels + 1} {
		if inHeadStart(0, b) {
			t.Errorf("best %d: level 1 should be played in full", b)
		}
	}
}

func TestQuickAfter(t *testing.T) {
	f := 1.0
	for i := 0; i < 3; i++ {
		f = quickAfter(f, true)
	}
	want := quickStep * quickStep * quickStep
	if f < want-1e-9 || f > want+1e-9 {
		t.Errorf("three right: %v, want %v", f, want)
	}
	for i := 0; i < 20; i++ {
		f = quickAfter(f, true)
	}
	if f != quickFloor {
		t.Errorf("many right: %v, want the floor %v", f, quickFloor)
	}
	if quickAfter(f, false) != 1 {
		t.Error("a wrong answer should give the whole time back")
	}
	if quickAfter(0, true) != quickStep {
		t.Error("the first right answer, from nothing kept: one step")
	}
}
