package game

import (
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/quiz"
	"gehoer/internal/run"
)

// A right answer goes on by itself. An interval waits for its bonus
// round; one that has none, as its notes were shown, goes on once the
// tones that follow the answer have sounded.
func TestAdvanceWithoutBonus(t *testing.T) {
	const now = 100.0
	tones := []run.Event{{At: 100.15, Midi: 60}, {At: 100.7, Midi: 67}}
	for _, c := range []struct {
		name     string
		kind     drill.Kind
		bonus    run.BonusState
		schedule []run.Event
		want     float64 // 0: left as it was
	}{
		{"interval, a bonus round", drill.KindInterval, run.BonusOpen,
			tones, 0},
		{"interval, no bonus round", drill.KindInterval, run.BonusNone,
			tones, 100.7 + advanceRight},
		{"interval, nothing sounds", drill.KindInterval, run.BonusNone,
			nil, now + advanceRight},
		{"another kind", drill.KindScale, run.BonusNone, tones, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := rightGame()
			g.q.setKind(quiz.Asked{Kind: c.kind})
			g.q.bonus.State = c.bonus
			g.Timeline.Events = c.schedule
			g.advanceWithoutBonus(now)
			if got := g.juice.advanceAt; got != c.want {
				t.Errorf("goes on at %.2f, want %.2f", got,
					c.want)
			}
		})
	}
}
