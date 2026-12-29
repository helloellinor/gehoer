package praise

import (
	"math/rand/v2"
	"testing"
)

// What a line of the log is said to have given is never more than it
// gave, whatever the combo, the luck and the pause before an answer is
// taken (answerPause in internal/game) were.
func TestLeastPointsIsNeverMore(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 1))
	least, all := 0, 0
	for range 200_000 {
		thought := 6 * r.Float64() // as the log has it
		a := Answer{Lesson: r.IntN(2) == 0, Streak: 1 + r.IntN(20)}
		a.Right = a.Streak + r.IntN(5)
		// the points: from up to a tenth later, and given up to a
		// tenth before the line is written
		a.Thinking = max(0, thought-0.2*r.Float64())
		got, _ := ScoreRight(a, r.Float64)
		n := LeastPoints(int(thought*1000), a.Lesson)
		if n > got || n < BasePoints {
			t.Fatalf("%.3f s, %+v: at least %d, and it gave %d",
				thought, a, n, got)
		}
		least, all = least+n, all+got
	}
	if least < all/6 {
		t.Errorf("only %d of %d points are told of", least, all)
	}
}
