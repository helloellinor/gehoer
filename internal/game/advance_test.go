package game

import (
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/quiz"
)

// A right answer goes on by itself. An interval waits for its bonus
// round; one that has none, as its notes were shown, goes on once the
// tones that follow the answer have sounded.
func TestAdvanceWithoutBonus(t *testing.T) {
	const now = 100.0
	tones := []event{{at: 100.15, midi: 60}, {at: 100.7, midi: 67}}
	for _, c := range []struct {
		name     string
		kind     drill.Kind
		bonus    int
		schedule []event
		want     float64 // 0: left as it was
	}{
		{"interval, a bonus round", drill.KindInterval, bonusPending,
			tones, 0},
		{"interval, no bonus round", drill.KindInterval, bonusNone,
			tones, 100.7 + advanceRight},
		{"interval, nothing sounds", drill.KindInterval, bonusNone,
			nil, now + advanceRight},
		{"another kind", drill.KindScale, bonusNone, tones, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := rightGame()
			g.setKind(quiz.Asked{Kind: c.kind})
			g.bonus.state = c.bonus
			g.schedule = c.schedule
			g.advanceWithoutBonus(now)
			if got := g.juice.advanceAt; got != c.want {
				t.Errorf("goes on at %.2f, want %.2f", got,
					c.want)
			}
		})
	}
}
