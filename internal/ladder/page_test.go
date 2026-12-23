package ladder

import "testing"

// The notes are written in the question's own clef: the note on the
// bottom line is E4 in the G clef, and G2 in the F clef. What the page
// asks, sounds and counts is held by TestOwnPages in game, which has the
// window it needs.
func TestClef(t *testing.T) {
	for _, c := range []struct {
		clef   string
		bass   bool
		letter int
	}{
		{"G", false, 30}, // E4
		{"F", true, 18},  // G2
	} {
		q := Question{Bass: c.bass}
		if got := q.pos(c.letter); got != 0 {
			t.Errorf("%s clef: the bottom line's note at %d",
				c.clef, got)
		}
	}
}
