package game

import (
	"testing"

	"gehoer/internal/commons"
)

// The tone ladder writes its notes in its own clef, whatever was
// played before it: a run of Spel or a review leaves its mode, and the
// clef of its last question, behind.
func TestLadderKeepsItsClef(t *testing.T) {
	modes := map[string]mode{
		"lesson": modeLesson, "review": modeReview, "blitz": modeBlitz,
	}
	for name, m := range modes {
		for _, bass := range []bool{false, true} {
			g := new(Game).wire()
			g.program, g.mode = -1, m
			g.reviewBass, g.blitz.bass = !bass, !bass
			g.Screen = commons.ScreenStep
			g.step.bass = bass
			line, clef := 30, "G" // E4, on the bottom line
			if bass {
				line, clef = 18, "F" // G2
			}
			if got := g.pos(line); got != 0 {
				t.Errorf("%s clef after a %s: the bottom "+
					"line's note at %d, want 0",
					clef, name, got)
			}
		}
	}
}
