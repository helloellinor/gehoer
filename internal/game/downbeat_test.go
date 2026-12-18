package game

import (
	"math"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/look"
)

// The heavy click is the first of every bar: clicks 0, 4, 8 … and
// no other.
func TestDownbeat(t *testing.T) {
	for n := 0; n < 4*drill.RhythmBeats; n++ {
		if downbeat(n) != (n%4 == 0) {
			t.Errorf("click %d heavy: %v", n, downbeat(n))
		}
	}
}

// A bar begins on a heavy click, also when the click is moved to
// begin it at once (nextCleanBeat, Sak 173) from the middle of a bar,
// and when it is heard again from the next bar line.
func TestBarBeginsOnDownbeat(t *testing.T) {
	now := 0.0
	old := look.Seconds
	defer func() { look.Seconds = old }()
	look.Seconds = func() float64 { return now }

	g := new(Game).wire()
	g.rhythm = rhythm{beat: 0.75}
	r := &g.rhythm
	// heavy reports whether the click at moment at was heavy, as
	// the frames went on till a little after it
	heavy := func(at float64) bool {
		found, was := false, false
		for ; now < at+0.2; now += 1.0 / 60 {
			from := r.clicks
			g.clickRhythm(now)
			for n := from; n < r.clicks; n++ {
				when := r.origin + float64(n)*r.beat
				if math.Abs(when-at) < 1e-9 {
					found, was = true, downbeat(n)
				}
			}
		}
		if !found {
			t.Fatalf("no click at %.3f s", at)
		}
		return was
	}
	for _, wait := range []float64{1.3, 2.05, 7.9} {
		now += wait // to a moment off the beat, in the middle of a bar
		g.clickRhythm(now)
		if at := r.nextCleanBeat(); !heavy(at) {
			t.Errorf("bar begun at %.2f s: light first click", at)
		}
		if at := r.nextBarLine(1); !heavy(at) {
			t.Errorf("bar heard again at %.2f s: light first click",
				at)
		}
	}
}
