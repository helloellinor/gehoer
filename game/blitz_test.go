package game

import (
	"testing"

	"gehoer/localization"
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
	buildShapes(localization.NewNynorskLocalization("C", "dur"))
	for i, sh := range shapes[kindInterval] {
		for _, shift := range []int{0, bassShift} {
			first, span := blitzRoots(sh, shift)
			low := staffPos(first + shift)
			high := staffPos(first + span - 1 + sh.steps[0] + shift)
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
	seen := func(level int) (styles [styleCount]bool, bass bool) {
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
		ok := s[styleUp] && s[styleDown] == w.down &&
			s[styleTogether] == w.together && bass == w.bass
		if !ok {
			t.Errorf("level %d: styles %v, bass %v",
				level+1, s, bass)
		}
	}
	if s, _ := seen(len(blitzLadder) + 1); !s[styleTogether] {
		t.Error("the last levels have no intervals together")
	}
	// a run starts two levels below the best, never below the first
	for best, start := range []int{0, 0, 0, 0, 1, 2, 3} {
		if got := blitzStart(best); got != start {
			t.Errorf("best %d starts at %d, want %d",
				best, got, start)
		}
	}
}
