package game

import "testing"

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
	if blitzStyle(len(blitzLadder)-1, 5) != styleUp || blitzStyle(len(blitzLadder)+1, 2) != styleTogether {
		t.Fatal("styles do not follow the levels")
	}
}
