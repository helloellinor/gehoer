package rhythm

import (
	"testing"

	"gehoer/internal/drill"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The strip with the bar stands still through a lesson: where it is, and
// where its lines are, hangs on the window and on how many hands play, and
// not on the bar asked, on what is shown, or on the answer.
func TestStripStandsStill(t *testing.T) {
	for _, hands := range []int{drill.HandsOne, drill.HandsOne + 1} {
		p := newPage()
		r := &p.round
		r.stage.Hands = hands
		type places struct {
			strip rl.Rectangle
			line  [2]float32
			space float32
		}
		now := func() places {
			s, _, _, _ := p.rhythmParts()
			l, _, sp := r.rhythmRows(s, s.Width/drill.RhythmBeats)
			return places{s, l, sp}
		}
		first := now()
		if first.strip.Width <= 0 || first.strip.Height <= 0 {
			t.Fatalf("no strip: %v", first.strip)
		}
		for _, step := range []int{drill.StepName, drill.StepRead,
			drill.StepReadNamed, drill.StepCorrect} {
			for state := rhythmPlays; state <= rhythmDone; state++ {
				r.step, r.state = step, state
				r.bars[drill.HandR] = []int{step % 3, 1}
				r.asked++
				if got := now(); got != first {
					t.Errorf("%d hands, step %d, state %d: "+
						"%v, not %v", hands, step,
						state, got, first)
				}
			}
		}
	}
}
