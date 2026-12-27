package rhythm

import (
	"slices"
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/drill"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Finn feilen writes one bar and plays another. In every stage the two
// part in one cell alone, by enough to be heard, and that cell is the
// answer taken. «To mot tre» once had no cell to swap: what was played was
// what was written, and no answer was right.
//
// The file's name puts it after trace_test.go, which must draw its luck
// first (see TestCounted there).

// heardApart is the least time, in seconds, that a stroke must come from
// where it is written for the ear to be sure: twice what a stroke may be
// off and still be in time (rhythmTolerance, 90 ms).
const heardApart = 0.18

// faultStages are the stages that have a lesson of Finn feilen, by their
// places among the programs.
func faultStages(t *testing.T) (programs []int) {
	for i, p := range drill.BuildPrograms() {
		if p.Kind == drill.KindRhythm {
			programs = append(programs, i)
		}
	}
	if len(programs) != len(drill.RhythmStages) {
		t.Fatalf("%d programs of %d stages", len(programs),
			len(drill.RhythmStages))
	}
	return programs
}

// TestOneCellDiffers makes many bars of every stage.
func TestOneCellDiffers(t *testing.T) {
	tr := newTracer(t)
	tr.begin("many bars")
	for _, i := range faultStages(t) {
		st := drill.RhythmStages[tr.p.Programs[i].Stage]
		tr.p.Start(i, drill.StepCorrect, false)
		places := map[int]int{}
		for range 1000 {
			tr.p.nextRhythm()
			r := &tr.p.round
			if fault := oneFault(r); fault != "" {
				t.Errorf("%s: %s: written %v, played %v",
					st.ID, fault, r.bars, r.played)
				break
			}
			places[r.changed]++
		}
		if len(places) < 2 {
			t.Errorf("%s: the fault is only ever at %v", st.ID,
				places)
		}
	}
}

// oneFault tells what is wrong with a bar of Finn feilen, or "".
func oneFault(r *round) string {
	was, is := r.bars[drill.HandR], r.played[drill.HandR]
	if len(was) != len(is) {
		return "not as many cells"
	}
	var differ []int
	for i := range was {
		if was[i] != is[i] {
			differ = append(differ, i)
		}
	}
	if !slices.Equal(differ, []int{r.changed}) {
		return "not the one cell that is the answer"
	}
	left := r.bars[drill.HandL]
	if r.stage.Hands == drill.HandsSame {
		left = is
	}
	if !slices.Equal(r.played[drill.HandL], left) {
		return "the left hand is not as it should be"
	}
	if apart(drill.BarOnsets(was), drill.BarOnsets(is))*r.beat <
		heardApart {
		return "too little to be heard"
	}
	return ""
}

// apart is how far, in beats, the stroke that is most alone in one bar is
// from the nearest in the other.
func apart(a, b []float64) float64 {
	most := 0.0
	for _, two := range [][2][]float64{{a, b}, {b, a}} {
		for _, at := range two[0] {
			near := float64(drill.RhythmBeats)
			for _, o := range two[1] {
				near = min(near, max(at-o, o-at))
			}
			most = max(most, near)
		}
	}
	return most
}

// TestFaultFound plays each lesson of Finn feilen through, by its keys:
// with the cell that differs it is passed, with another it is not.
func TestFaultFound(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cards' own file
	tr := newTracer(t)
	for _, i := range faultStages(t) {
		for _, find := range []bool{true, false} {
			tr.begin("Finn feilen")
			p := tr.p
			program := p.Programs[i]
			lesson := program.Lessons[drill.StepCorrect]
			p.Start(i, drill.StepCorrect, false)
			for range lesson.Questions {
				tr.state(rhythmWaits)
				r := &p.round
				at := r.changed
				if !find {
					at = (at + 1) % len(r.bars[drill.HandR])
				}
				tr.key(rl.KeyOne + int32(at))
				tr.key(rl.KeyEnter)
			}
			best, _ := p.Progress.BestScore(program.ID,
				drill.StepCorrect)
			want := 0
			if find {
				want = 100
			}
			if p.Screen != commons.ScreenProgram || best != want {
				t.Errorf("%s, found %v: %d %%, want %d",
					program.ID, find, best, want)
			}
		}
	}
}
