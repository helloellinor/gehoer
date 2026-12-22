package commons

import (
	"testing"

	"gehoer/internal/drill"
)

// A lesson opens when the one before it is passed, with 80 % right or
// more. The first is always open, and so is free practice (program -1).
// Were this wrong, the player would be locked out of a lesson they have
// earned, or thrown into one that is too hard.
func TestLessonOpen(t *testing.T) {
	s := State{
		Programs: []drill.Program{{ID: "easy"}, {ID: "hard"}},
		Progress: &drill.Progress{Best: map[string]int{}},
	}
	s.Progress.Record("easy", 0, 80)
	s.Progress.Record("easy", 1, 79)
	for _, c := range []struct {
		what            string
		program, lesson int
		want            bool
	}{
		{"the first lesson", 0, 0, true},
		{"after one passed with 80 %", 0, 1, true},
		{"after one tried, with 79 %", 0, 2, false},
		{"after one never tried", 0, 3, false},
		{"the first of another program", 1, 0, true},
		{"passed in another program only", 1, 1, false},
		{"free practice", -1, 5, true},
	} {
		if got := s.LessonOpen(c.program, c.lesson); got != c.want {
			t.Errorf("%s: open is %v, want %v", c.what, got, c.want)
		}
	}
}
