package rhythm

import (
	"fmt"
	"math"
	"testing"

	"gehoer/internal/control"
	"gehoer/internal/drill"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The timing, played through on phones and computers that make no sound:
// slow outputs and quick ones, slow screens and quick ones, and every
// tempo. The player here strikes on the click exactly as it is heard, and
// must be told so.

// machine is what a player may hold in the hand.
type machine struct {
	delay, piece float64 // seconds
	frames       float64 // a second
}

var machines = []machine{
	{0.005, 0.003, 120}, // hardly any delay
	{0.028, 0.010, 60},  // a Mac's speakers
	{0.028, 0.010, 30},
	{0.17, 0.040, 60}, // a phone with a large buffer
	{0.17, 0.020, 90},
	{0.17, 0.040, 24},  // and a slow picture
	{0.31, 0.020, 120}, // Bluetooth
}

// play opens a stage's reading on m at a tempo, and strikes its bar in,
// each stroke off seconds from where it is heard. It gives how far off
// the page took the strokes to be, one by one.
func (tr *tracer) play(m machine, stage string, bpm, off float64) (
	took []float64, good bool) {
	tr.begin(stage)
	tr.now += math.Mod(bpm*m.delay, 0.1) // frames fall anywhere
	tr.step = 1 / m.frames
	*tr.dev = device{piece: m.piece, delay: m.delay, fast: 50e-6,
		noise: 0.002, now: tr.dev.now}
	p, r := tr.p, &tr.p.round
	for i := range drill.RhythmStages {
		if s := drill.RhythmStages[i]; s.ID == stage {
			p.Progress.RhythmBpm = map[string]float64{s.Title: bpm}
		}
	}
	tr.stage(stage, drill.StepRead, false)
	tr.strike(off, 0, true)
	for h := range r.hands() {
		for i, t := range r.taps[h] {
			took = append(took,
				t-r.barStart()-r.onsets[h][i]*r.beat)
		}
	}
	return took, r.good
}

// eachWay runs a check of every machine, tempo and kind of bar.
func eachWay(t *testing.T, check func(t *testing.T, tr *tracer, m machine,
	stage string, bpm float64)) {
	t.Setenv("HOME", t.TempDir()) // the cards' own file
	tr := newTracer(t)
	for _, m := range machines {
		for _, bpm := range []float64{40, 60, 80, 120} {
			for _, stage := range []string{"halves", "triple",
				"sixteenths", "turns", "two-against-three"} {
				t.Run(fmt.Sprintf("%.0fms/%.0ffps/%.0fbpm/%s",
					m.delay*1000, m.frames, bpm, stage),
					func(t *testing.T) {
						check(t, tr, m, stage, bpm)
					})
			}
		}
	}
}

// A stroke on the click is on the click: right, and within three
// thousandths of a second of it, with no lean to either side.
func TestOnTheBeatIsPerfect(t *testing.T) {
	sum, n := 0.0, 0
	eachWay(t, func(t *testing.T, tr *tracer, m machine, stage string,
		bpm float64) {
		took, good := tr.play(m, stage, bpm, 0)
		if !good || len(took) == 0 {
			t.Errorf("judged wrong: %.4f", took)
		}
		for _, off := range took {
			sum, n = sum+off, n+1
			if math.Abs(off) > 0.003 {
				t.Errorf("a stroke on the beat was taken to "+
					"be %+.1f ms off", off*1000)
			}
		}
	})
	if lean := sum / float64(n) * 1000; math.Abs(lean) > 0.3 {
		t.Errorf("%d strokes lean %+.2f ms", n, lean)
	} else {
		t.Logf("%d strokes lean %+.2f ms", n, lean)
	}
}

// Early and late have the same room: a little inside the limit is right to
// both sides, and a little outside it is wrong to both.
func TestEarlyAndLateAreAlike(t *testing.T) {
	eachWay(t, func(t *testing.T, tr *tracer, m machine, stage string,
		bpm float64) {
		tr.play(m, stage, bpm, 0)
		r := &tr.p.round
		limit := math.Inf(1) // the narrowest of the hands'
		for h := range r.hands() {
			limit = min(limit, r.beat*rhythmTolerance(
				r.onsets[h], r.tempoScale()))
		}
		for _, side := range []float64{-1, 1} {
			// the bar is drawn anew, but from the same source
			_, good := tr.play(m, stage, bpm, side*(limit-0.005))
			if !good {
				t.Errorf("%+.0f ms: judged wrong",
					side*(limit-0.005)*1000)
			}
			_, good = tr.play(m, stage, bpm, side*(limit+0.005))
			if good {
				t.Errorf("%+.0f ms: judged right",
					side*(limit+0.005)*1000)
			}
		}
	})
}

// A stroke that is in time is drawn on its mark, early or late within the
// limit, and one out of time beside it, on the side it fell.
func TestStrokesInTimeStandOnTheirMarks(t *testing.T) {
	eachWay(t, func(t *testing.T, tr *tracer, m machine, stage string,
		bpm float64) {
		for _, off := range []float64{-0.03, 0.03, -0.3, 0.3} {
			tr.play(m, stage, bpm, off)
			r := &tr.p.round
			for h := range r.hands() {
				for i := range r.taps[h] {
					if i >= len(r.onsets[h]) {
						continue
					}
					beside := r.shownAt(h, i) - r.onsets[h][i]
					fell := r.struckAt(h, i) - r.onsets[h][i]
					want := 0.0
					if math.Abs(fell) > rhythmTolerance(
						r.onsets[h], r.tempoScale()) {
						want = fell
					}
					if beside != want {
						t.Errorf("%+.0f ms: %.3f beats beside "+
							"its mark, want %.3f",
							off*1000, beside, want)
					}
					if off == 0.03 && want != 0 {
						t.Errorf("30 ms late is out of time")
					}
				}
			}
		}
	})
}

// How long the pad or the key is held is no matter: the page never asks.
// A half note tapped short is as right as any.
func TestHoldingIsNoMatter(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cards' own file
	tr := newTracer(t)
	tr.begin("long notes")
	c := drill.RhythmCard{Task: drill.TaskRead, Bars: [2][]int{
		{drill.CellTaa, drill.CellTaa}}}
	tr.p.AskCard(drill.RhythmCardID(c), c)
	tr.strike(0, 0, false)
	if !tr.p.round.good {
		t.Error("two half notes, tapped, are judged wrong")
	}
}

// Headphones are taken on while the bar is struck: it is begun again,
// counted in, and then goes by their delay. Nothing is counted wrong.
func TestOutputChangesMidway(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cards' own file
	tr := newTracer(t)
	tr.begin("headphones")
	tr.stage("halves", drill.StepRead, false)
	p, r := tr.p, &tr.p.round
	tr.at(tr.dev.heardAt(r.starts))
	tr.key(rl.KeySpace)
	tr.dev.delay = 0.25
	tr.at(tr.now + 0.5)
	if _, struck := r.firstTap(); r.state != rhythmPlays || struck {
		t.Fatal("the bar was not begun again")
	}
	if _, _, ok := r.counting(max(p.now(), r.at)); !ok || r.retried {
		t.Errorf("counted in %v, taken for asked for again %v", ok,
			r.retried)
	}
	tr.strike(0, 0, false)
	if !r.good || r.asked != 1 {
		t.Errorf("good %v, %d asked", r.good, r.asked)
	}
}

// Over headphones, the device once cannot tell how late they are, while the
// bar is struck: the bar goes on.
func TestMissedDelayMidway(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cards' own file
	tr := newTracer(t)
	tr.begin("a miss")
	tr.dev.delay = 0.17
	tr.stage("halves", drill.StepRead, false)
	r := &tr.p.round
	tr.at(tr.dev.heardAt(r.starts))
	tr.key(rl.KeySpace)
	starts := r.starts
	tr.dev.mute = 1
	tr.at(tr.now + 0.5)
	if tr.dev.mute != 0 {
		t.Fatal("the device was not asked")
	}
	if _, struck := r.firstTap(); !struck || r.starts != starts {
		t.Error("the bar was begun again")
	}
}

// A stroke is judged by when it came, however late the frame that hears
// of it.
func TestSlowFrameKeepsTheStroke(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cards' own file
	for _, late := range []float64{0.1, 0.3, 0.6} {
		tr := newTracer(t)
		tr.begin("a slow frame")
		tr.stage("halves", drill.StepRead, false)
		tr.state(rhythmWaits)
		r := &tr.p.round
		step := tr.step
		for i, o := range r.onsets[0] {
			moment := tr.dev.heardAt(r.starts + o*r.beat)
			tr.at(moment - step)
			if tr.when = moment; i == len(r.onsets[0])-1 {
				tr.step = late // the last stroke's frame
			}
			tr.key(rl.KeySpace)
			tr.step = step
		}
		tr.state(rhythmDone)
		if !r.good {
			t.Errorf("a frame %v s late: judged wrong", late)
		}
	}
}

// A tap along with the count that the page hears of late, in the frame that
// lets the player in, is no stroke of the bar's. One just after that moment
// is.
func TestLateCountInTapIsNoStroke(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cards' own file
	for _, c := range []struct {
		off    float64 // from when strokes begin to count
		struck bool
	}{{-0.25, false}, {-0.01, false}, {0.01, true}} {
		tr := newTracer(t)
		tr.begin("a late count-in tap")
		tr.stage("halves", drill.StepRead, false)
		r := &tr.p.round
		opens := tr.dev.heardAt(r.opens)
		tr.at(opens - 0.3)
		tr.step = opens + 0.05 - tr.now // a slow frame, past it
		tr.when, tr.felt = opens+c.off, 0
		tr.dev.puts = nil
		tr.key(rl.KeySpace)
		if r.state != rhythmWaits {
			t.Fatal("the player was not let in")
		}
		if _, struck := r.firstTap(); struck != c.struck {
			t.Errorf("%+.0f ms: taken for a stroke %v", c.off*1000,
				struck)
		}
	}
}

// The player's own stroke sounds where it can be heard as the stroke. Where
// the output is too slow for that it is felt.
func TestOwnStrokeIsHeardOrFelt(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cards' own file
	tr := newTracer(t)
	for _, c := range []struct {
		delay float64
		felt  bool
	}{{0.03, false}, {0.17, true}} {
		tr.begin("a stroke")
		tr.dev.delay = c.delay
		tr.stage("halves", drill.StepRead, false)
		tr.felt = 0
		tr.state(rhythmWaits)
		_, tap, _, _ := tr.p.rhythmParts()
		tr.dev.puts = nil
		tr.taps = []control.Tap{{At: rl.NewVector2(
			tap.Rect.X+9, tap.Rect.Y+9)}}
		tr.frame()
		if heard := len(tr.dev.puts) > 0; heard == c.felt ||
			(tr.felt == 1) != c.felt {
			t.Errorf("%v s late: heard %v, felt %d times", c.delay,
				heard, tr.felt)
		}
	}
}
