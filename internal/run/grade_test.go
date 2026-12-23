package run

import (
	"testing"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

func TestGrade(t *testing.T) {
	for _, c := range []struct {
		correct  bool
		replays  int
		thinking float64
		want     fsrs.Rating
	}{
		{true, 0, 2, fsrs.Good},
		{true, 0, 10, fsrs.Good},
		{true, 0, 10.1, fsrs.Hard},
		{true, 1, 2, fsrs.Hard},
		{false, 0, 2, fsrs.Again},
		{false, 2, 30, fsrs.Again},
	} {
		got := Grade(c.correct, c.replays, c.thinking)
		if got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}
