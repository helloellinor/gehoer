package sound

import (
	"math"
	"math/rand"
	"os/exec"
	"path/filepath"
	"testing"
)

// A sound begins on the very frame asked for, in whatever pieces the mixer
// works. It is C, tried in C.
func TestTrackIsExact(t *testing.T) {
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("no C compiler")
	}
	bin := filepath.Join(t.TempDir(), "track")
	args := []string{"-Wall", "-Werror", "-Wno-unused-function", "-o",
		bin, "testdata/track_test.c", "-lm"}
	args = append(args, trackFlags...)
	if out, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := exec.Command(bin).CombinedOutput(); err != nil {
		t.Errorf("%v: %s", err, out)
	}
}

// fakeOutput is a phone or computer: it mixes in pieces, and what is mixed
// is heard after a delay.
type fakeOutput struct {
	now    float64
	piece  float64 // seconds mixed at a time
	delay  float64 // from mixed till heard
	fast   float64 // how much faster its clock runs than the game's
	noise  float64 // how far off its answers are, at the most
	silent bool    // it cannot tell
}

func (o *fakeOutput) mixed() float64 {
	return math.Ceil(o.now*(1+o.fast)/o.piece) * o.piece
}

// heard is the second heard now, in truth.
func (o *fakeOutput) heard() float64 {
	return o.now*(1+o.fast) - o.delay
}

func (o *fakeOutput) track() *Track {
	return NewTrack(Output{
		Mixed: o.mixed,
		Zero: func() (float64, bool) {
			off := (rand.Float64()*2 - 1) * o.noise
			return off - o.heard(), !o.silent
		},
	})
}

// run looks once a frame for so many seconds, and gives how far off the
// track was at the most, from its first half second on.
func (o *fakeOutput) run(t *Track, seconds float64) (worst float64) {
	for from := o.now; o.now < from+seconds; o.now += 1.0 / 60 {
		t.Look(o.now)
		if o.now > from+0.5 {
			worst = max(worst, math.Abs(t.Heard(o.now)-o.heard()))
		}
	}
	return worst
}

// The track knows what is heard to a few thousandths of a second, though
// the answers are rough, the two clocks drift apart, and the delay is long.
func TestTrackKnowsWhatIsHeard(t *testing.T) {
	for _, delay := range []float64{0.01, 0.03, 0.17, 0.3} {
		o := &fakeOutput{now: 100, piece: 0.02, delay: delay,
			fast: 50e-6, noise: 0.004}
		tr := o.track()
		if off := o.run(tr, 600); off > 0.004 {
			t.Errorf("delay %v: %.1f ms off", delay, off*1000)
		}
		if tr.Jumps() != 0 || !tr.Known() {
			t.Errorf("delay %v: %d jumps, known %v", delay,
				tr.Jumps(), tr.Known())
		}
	}
}

// Headphones are taken on in the middle: within a tenth of a second or
// three the track goes by their delay, and says that it jumped, once.
func TestTrackFollowsTheOutput(t *testing.T) {
	o := &fakeOutput{now: 100, piece: 0.02, delay: 0.17, noise: 0.003}
	tr := o.track()
	o.run(tr, 5)
	o.delay = 0.26
	if off := o.run(tr, 5); off > 0.004 {
		t.Errorf("%.1f ms off after the change", off*1000)
	}
	if tr.Jumps() != 1 {
		t.Errorf("%d jumps, want 1", tr.Jumps())
	}
}

// One wild answer is not taken for a new output.
func TestTrackLetsASlipBe(t *testing.T) {
	o := &fakeOutput{now: 100, piece: 0.02, delay: 0.17, noise: 0.003}
	tr := o.track()
	o.run(tr, 5)
	o.noise = 0.4
	tr.Look(o.now + 1)
	o.noise = 0.003
	if off := o.run(tr, 5); off > 0.004 || tr.Jumps() != 0 {
		t.Errorf("%.1f ms off, %d jumps", off*1000, tr.Jumps())
	}
}

// An answer or a few that do not come change nothing: the track goes by what
// it was last told, also when it had hardly been told anything.
func TestTrackLetsAMissBe(t *testing.T) {
	for _, told := range []float64{0.05, 5} { // seconds before the miss
		for misses := 1; misses <= 4; misses++ {
			o := &fakeOutput{now: 100, piece: 0.02, delay: 0.17,
				noise: 0.003}
			tr := o.track()
			o.run(tr, told)
			o.silent = true
			for range misses {
				o.now += askEvery + 0.01
				tr.Look(o.now)
			}
			off := math.Abs(tr.Heard(o.now) - o.heard())
			o.silent = false
			off = max(off, o.run(tr, 5))
			if off > 0.004 || tr.Jumps() != 0 || !tr.Known() {
				t.Errorf("%d missed after %v s: %.1f ms off, "+
					"%d jumps, known %v", misses, told,
					off*1000, tr.Jumps(), tr.Known())
			}
		}
	}
}

// A platform that stops telling is given up after about a second, and the
// track goes on by a guess. When it tells again, that is taken at once.
func TestTrackGivesUpASilentOutput(t *testing.T) {
	o := &fakeOutput{now: 100, piece: 0.02, delay: 0.17, noise: 0.003}
	tr := o.track()
	o.run(tr, 5)
	o.silent = true
	o.run(tr, 0.5)
	if !tr.Known() {
		t.Error("given up within half a second")
	}
	o.run(tr, 1)
	if tr.Known() || tr.Jumps() != 1 {
		t.Errorf("silent for 1.5 s: known %v, %d jumps", tr.Known(),
			tr.Jumps())
	}
	o.silent = false
	if off := o.run(tr, 5); off > 0.004 || !tr.Known() ||
		tr.Jumps() != 2 {
		t.Errorf("telling again: %.1f ms off, known %v, %d jumps",
			off*1000, tr.Known(), tr.Jumps())
	}
}

// Where the platform cannot tell, the track goes on by a guess, and says
// so.
func TestTrackGuesses(t *testing.T) {
	o := &fakeOutput{now: 100, piece: 0.04, silent: true}
	tr := o.track()
	o.run(tr, 60)
	lag := tr.Mixed() - tr.Heard(o.now)
	if tr.Known() || tr.Jumps() != 0 || lag < 0 || lag > 0.12 {
		t.Errorf("known %v, %d jumps, %.0f ms behind the mixer",
			tr.Known(), tr.Jumps(), lag*1000)
	}
}
