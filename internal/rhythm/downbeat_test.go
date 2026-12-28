package rhythm

import (
	"math"
	"testing"

	"gehoer/internal/drill"
)

// The heavy click is the first of every bar: clicks 0, 4, 8 … and
// no other.
func TestOpensBar(t *testing.T) {
	for n := -8; n < 4*drill.RhythmBeats; n++ {
		if opensBar(n) != (n%4 == 0) {
			t.Errorf("click %d heavy: %v", n, opensBar(n))
		}
	}
}

// The click never stops: one a beat, to the sample, each once, whatever
// becomes of the questions; and every bar begins on a heavy one, also when
// the click is moved to begin it at once (nextCleanBeat, Sak 173).
func TestClickGoesOn(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cards' own file
	tr := newTracer(t)
	tr.begin("the click")
	p, r := tr.p, &tr.p.round
	tr.stage("halves", drill.StepRead, false)
	var clicks []strike
	var bars []float64
	for n := range 40 * 60 {
		tr.now += tr.step
		p.Update()
		switch n % 500 {
		case 130, 333: // begun again in the middle of a bar
			p.playRhythm()
			bars = append(bars, r.at)
		case 480:
			r.state = rhythmDone
		}
		// what has begun to sound can no longer be taken back
		for len(tr.dev.puts) > 0 && tr.dev.puts[0].at < tr.dev.mixed() {
			clicks = append(clicks, tr.dev.puts[0])
			tr.dev.puts = tr.dev.puts[1:]
		}
	}
	for i := 1; i < len(clicks); i++ {
		gap := clicks[i].at - clicks[i-1].at
		if math.Abs(gap-r.beat) > 1e-6 {
			t.Fatalf("click %d comes %.4f s after the last", i, gap)
		}
	}
	if n := len(clicks); n < 52 || n > 54 {
		t.Errorf("%d clicks in 40 s at 80 a minute", n)
	}
	for _, at := range bars {
		for _, c := range clicks {
			if math.Abs(c.at-at) < 1e-6 && c.clip != p.Downbeat {
				t.Errorf("the bar at %.2f begins on a light "+
					"click", at)
			}
		}
	}
}
