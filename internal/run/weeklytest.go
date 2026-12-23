package run

import "gehoer/internal/drill"

// Vekeprøve: every interval the player knows is asked once, and nothing
// tells right or wrong until the end. Why there is such a test is told in
// game's weeklytest.go, which asks its questions. What is kept of it when
// it is over is drill.WeeklyTest.

// WeeklyTestPlays is how often a question of Vekeprøve may sound: once,
// and twice again.
const WeeklyTestPlays = 3

// WeeklyTestDays is how long after one Vekeprøve the next is due.
const WeeklyTestDays = 7

// WeeklyTest is a Vekeprøve while it is taken, and after, for its board.
// The zero WeeklyTest is none.
type WeeklyTest struct {
	Running bool
	Shapes  []int  // the intervals asked, in the order asked
	At      int    // the question now asked, in Shapes
	Right   []bool // per question answered, told at the end only
	Chosen  []int  // per question answered: the interval chosen
	// Done, Last and HadLast are for the board after it: it is over, and
	// last week's score
	Done    bool
	Last    drill.WeeklyTest
	HadLast bool
}

// Asked is the interval now asked.
func (t *WeeklyTest) Asked() int { return t.Shapes[t.At] }

// Answer keeps the interval chosen for the question now asked, and whether
// it was right: the caller judges, for it has the question before it. The
// question stands until Next.
func (t *WeeklyTest) Answer(chosen int, right bool) {
	t.Right = append(t.Right, right)
	t.Chosen = append(t.Chosen, chosen)
}

// Next goes on to the next question, and reports whether there is one.
func (t *WeeklyTest) Next() bool {
	t.At++
	return t.At < len(t.Shapes)
}

// Score is how many were answered right.
func (t *WeeklyTest) Score() int {
	n := 0
	for _, r := range t.Right {
		if r {
			n++
		}
	}
	return n
}

// Answers are the answers as they are saved: what was asked and what was
// chosen, in the order asked.
func (t *WeeklyTest) Answers() []drill.WeeklyTestAnswer {
	out := make([]drill.WeeklyTestAnswer, len(t.Chosen))
	for i, c := range t.Chosen {
		out[i] = drill.WeeklyTestAnswer{Asked: t.Shapes[i], Chosen: c}
	}
	return out
}

// MayReplay reports whether the question may sound again, when it has been
// played again so many times. Outside the test it always may.
func (t *WeeklyTest) MayReplay(replays int) bool {
	return !t.Running || replays < WeeklyTestPlays-1
}
