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
	Streak int  // right in a row, this one counted
	Right  int  // right in the run, this one counted
	Golden bool // a golden question: double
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
	if a.Golden {
		points *= 2 // gold: double
	}
	// now and then, out of the blue, a right answer is worth more; not
	// before a few are got right in the run, so it feels earned, not
	// given
	if a.Right >= surpriseFrom {
		luck = surprise(draw())
	}
	return points * luck.Times(), luck
}
