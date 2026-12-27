package run

import (
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
)

// The ladder starts with two intervals and ends with all twelve.
func TestBlitzLadder(t *testing.T) {
	if n := len(BlitzChoices(0)); n != 2 {
		t.Fatalf("level 1 has %d intervals, want 2", n)
	}
	last := BlitzChoices(len(BlitzLadder) - 1)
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
			first, span := BlitzRoots(sh, shift)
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
			styles[BlitzStyle(level, asked)] = true
			bass = bass || BlitzBass(level)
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
	if s, _ := seen(len(BlitzLadder) + 1); !s[drill.StyleTogether] {
		t.Error("the last levels have no intervals together")
	}
}

// The head start: the levels more than headStartLevels below the best
// pass quickly; a new player, or one near level 1, has none.
func TestInHeadStart(t *testing.T) {
	const best = 12 // level 12 reached, from 1
	full := best - 1 - headStartLevels
	for level := range full {
		if !InHeadStart(level, best) {
			t.Errorf("level %d (from 0) should be in the head start",
				level)
		}
	}
	if InHeadStart(full, best) {
		t.Errorf("level %d (from 0) should be played in full", full)
	}
	for _, b := range []int{0, 1, headStartLevels + 1} {
		if InHeadStart(0, b) {
			t.Errorf("best %d: level 1 should be played in full", b)
		}
	}
}

// A right answer fills one ball, a quick one two, any one the whole row in
// the head start; a wrong one none. Six win the level, and what is over is
// dropped: the next begins empty.
func TestPips(t *testing.T) {
	const slow, quick, wrong = 's', 'q', 'w'
	for _, c := range []struct {
		name, answers string
		best, level   int
		pips          []int // after each answer
	}{
		{"slow only", "ssssss", 1, 0, []int{1, 2, 3, 4, 5, 6}},
		{"quick only", "qqq", 1, 0, []int{2, 4, 6}},
		{"five and a quick one", "qqsq", 1, 0, []int{2, 4, 5, 6}},
		{"a wrong one midway", "sswqq", 1, 0, []int{1, 2, 2, 4, 6}},
		{"easy, slow", "s", 6, 1, []int{6}},
		{"easy, quick", "q", 6, 1, []int{6}},
		{"the first not easy", "sq", 6, 2, []int{1, 3}},
	} {
		b := Blitz{Lives: MaxLives, Level: c.level}
		for i, a := range c.answers {
			won := false
			if a == wrong {
				b.Wrong(1)
			} else {
				won = b.Right(a == quick, c.best)
			}
			if b.Pips != c.pips[i] || b.Level != c.level ||
				won != (b.Pips == PipsPerLevel) ||
				won != b.Pending {
				t.Errorf("%s, answer %d: won %v, %+v",
					c.name, i+1, won, b)
			}
		}
		if !b.Pending {
			continue
		}
		b.NextLevel(2)
		if b.Pips != 0 || b.Level != c.level+1 || b.Pending ||
			b.LevelAt != 2 {
			t.Errorf("%s, the next level: %+v", c.name, b)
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
