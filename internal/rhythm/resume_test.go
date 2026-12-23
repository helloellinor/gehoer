package rhythm

import (
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
)

// The player comes back after a minute away: a bar broken off begins
// again, with all its strokes still to come, and one not begun on, or
// answered, stands as it was.
func TestResume(t *testing.T) {
	seconds := look.Seconds
	defer func() { look.Seconds = seconds }()
	now := 100.0
	look.Seconds = func() float64 { return now }

	page := func(step int) *Page {
		now = 100
		p := newPage()
		p.Progress = &drill.Progress{} // no path: nothing is written
		p.Screen = commons.ScreenRhythm
		st := drill.RhythmStages[0]
		p.round = round{stage: st, tempoKey: st.Title, step: step,
			beat: 60 / st.Bpm, origin: now}
		p.round.bars = drill.MakeBars(st)
		p.round.setLines()
		p.playRhythm()
		return p
	}
	ahead := func(t *testing.T, r *round) {
		t.Helper()
		if len(r.cues) == 0 {
			t.Error("nothing is to sound")
		}
		for _, c := range r.cues {
			if c.sounded || c.at < now {
				t.Errorf("a stroke at %.2f, and it is %.2f",
					c.at, now)
			}
		}
	}

	t.Run("while the bar sounds", func(t *testing.T) {
		p := page(drill.StepHear)
		p.round.cues[0].sounded = true
		now += 60
		p.Resume()
		ahead(t, &p.round)
		if p.round.retried {
			t.Error("counted as asked for again")
		}
	})
	t.Run("while it is struck", func(t *testing.T) {
		p := page(drill.StepHear)
		p.round.cues = p.round.cues[:0] // heard
		p.round.state = rhythmWaits
		p.round.taps[drill.HandR] = []float64{now}
		now += 60
		p.Resume()
		ahead(t, &p.round)
		if _, struck := p.round.firstTap(); struck {
			t.Error("the strokes from before are kept")
		}
	})
	t.Run("before it is struck", func(t *testing.T) {
		p := page(drill.StepHear)
		p.round.cues = p.round.cues[:0]
		p.round.state = rhythmWaits
		now += 60
		p.Resume()
		if p.round.state != rhythmWaits || len(p.round.cues) > 0 {
			t.Error("a bar that waits is begun again")
		}
	})
	t.Run("while an answered bar is heard again", func(t *testing.T) {
		p := page(drill.StepHear)
		p.replayRhythm()
		now += 60
		p.Resume()
		if len(p.round.cues) > 0 || !p.round.replay {
			t.Error("the answer does not stand")
		}
	})
}
