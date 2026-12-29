package praise

// The score of a run: every right answer gives points, more when it
// comes quickly, and all of it is multiplied by the combo, the number of
// right answers in a row.

const (
	BasePoints = 10 // a right answer
	// extra for an answer at once, less until speedSeconds: quick is
	// worth five times slow
	speedPoints  = 40
	speedSeconds = 4.0 // after this, no speed points
	StarPoints   = 40  // the hidden tone named in time
	SlowPoints   = 10  // the hidden tone named, but late
)

// ComboSteps are the runs at which the combo goes up a step.
var ComboSteps = []int{3, 6, 10, 15}

// Combo is the multiplier of a run of right answers in a row: it grows
// slowly, a step at each of ComboSteps, and stops at ×5.
func Combo(streak int) int {
	c := 1
	for _, s := range ComboSteps {
		if streak >= s {
			c++
		}
	}
	return c
}

// Answer is what the score of a right answer depends on.
type Answer struct {
	Thinking float64 // seconds from the tones to the answer
	// in a lesson: there a right answer thought over is worth more,
	// not a quick one
	Lesson bool
	Streak int // right in a row, this one counted
	Right  int // right in the run, this one counted
}

// ScoreRight is the points of a right answer and the luck that
// multiplied them. draw gives the luck's r, from 0 to 1 (surprise); it
// is called only once the run has earned a chance of luck.
func ScoreRight(a Answer, draw func() float64) (points int, luck Luck) {
	speed := int(speedPoints * max(0, 1-a.Thinking/speedSeconds))
	if a.Lesson {
		// for learning: quietly, only in the points
		speed = int(speedPoints * min(1, a.Thinking/speedSeconds))
	}
	points = (BasePoints + speed) * Combo(a.Streak)
	// now and then, out of the blue, a right answer is worth more; not
	// before a few are got right in the run, so it feels earned, not
	// given
	if a.Right >= surpriseFrom {
		luck = surprise(draw())
	}
	return points * luck.Times(), luck
}

// LeastPoints is the least that a right answer can have given, when all
// that is known of it is its line in the log (cmd/server/mergelogs.go):
// millis is how long was thought, by the log. The combo and the luck are
// not in the line, and neither is where a run began, so they are not
// counted: from the times of two answers nobody can tell a new run from
// the next question.
//
// The log measures from the last tone, and the points from when it may be
// answered, a little later; and the line is written a little after the
// points are given. So a lesson, where time is worth points, has some
// taken off.
//
// It holds for all the logs there are. Until 2026-12-11 a right answer
// gave 50 and more, as much as the most here. If the points are changed
// so that they are fewer, this must still be right for the old lines.
func LeastPoints(millis int, lesson bool) int {
	const late = 0.25 // seconds, more than the two differ by
	a := Answer{Thinking: float64(millis+1) / 1000, Lesson: lesson}
	if lesson {
		a.Thinking = max(0, a.Thinking-late)
	}
	points, _ := ScoreRight(a, nil) // too early in a run for luck
	return points
}
