//go:build audiodebug

package sound

import "testing"

// A tap is counted once, to the first sound after it, and not at all when
// that sound comes too late to be the tap's.
func TestFirstSince(t *testing.T) {
	tap := int64(0)
	var taken int64
	when := func() int64 { return tap }
	from := func(at int64) float64 {
		return firstSince(when, &taken, tapWithin, at, at+50e6)
	}
	if got := from(1e9); got != 0 {
		t.Errorf("no tap yet: %v ms", got)
	}
	tap = 2e9
	if got := from(2e9 + 10e6); got != 60 {
		t.Errorf("the tap's sound: %v ms, want 60", got)
	}
	if got := from(2e9 + 20e6); got != 0 {
		t.Errorf("a second sound of the same tap: %v ms", got)
	}
	tap = 3e9
	if got := from(3e9 + tapWithin + 1); got != 0 {
		t.Errorf("a sound long after the tap: %v ms", got)
	}
}
