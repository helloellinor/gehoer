package scoreboard

import (
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/praise"
)

// The picture of a lesson's board hangs together: its numbers are those of
// its answers, and the lesson is passed.
func TestPreviewLesson(t *testing.T) {
	b := boardOf(t, 0)
	b.Screen = commons.ScreenResult
	b.Show(Result{}, 10)
	b.PreviewLesson()
	r := b.Result
	right := 0
	for _, a := range r.Answers {
		if a {
			right++
		}
	}
	if r.Right != right || r.Total != len(r.Answers) ||
		r.Percent != 100*r.Right/r.Total {
		t.Errorf("%d of %d, %d %%, with %d of %d answers right",
			r.Right, r.Total, r.Percent, right, len(r.Answers))
	}
	if !b.passed() {
		t.Error("the lesson is not passed")
	}
}

// The run a little short of the record is one the board calls nearly
// beaten.
func TestPreviewNearly(t *testing.T) {
	b := boardOf(t, 0)
	b.Show(Result{Run: praise.Run{Score: 1240, Record: true}}, 10)
	b.PreviewNearly()
	if !b.Result.Run.NearlyBeaten() {
		t.Error("the record is not nearly beaten")
	}
}
