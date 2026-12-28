package localization

import "testing"

// The names of the intervals, one for each number of semitones: they
// are keys in the catalog and stand on the answer buttons, so each is
// written out here.
func TestIntervalName(t *testing.T) {
	names := []string{
		"prim", "vesle sekund", "stor sekund", "vesle ters",
		"stor ters", "rein kvart", "tritonus", "rein kvint",
		"vesle sekst", "stor sekst", "vesle septim", "stor septim",
		"rein oktav",
		"vesle sekund + oktav", "stor sekund + oktav",
		"vesle ters + oktav", "stor ters + oktav",
		"rein kvart + oktav", "tritonus + oktav",
		"rein kvint + oktav", "vesle sekst + oktav",
		"stor sekst + oktav", "vesle septim + oktav",
		"stor septim + oktav", "prim + 2 oktav",
	}
	for n, want := range names {
		if got := IntervalName(n); got != want {
			t.Errorf("%d semitones: %q, want %q", n, got, want)
		}
	}
	if got := IntervalName(-1); got != "ukjent intervall" {
		t.Errorf("-1 semitones: %q", got)
	}
}
