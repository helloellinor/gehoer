package game

import (
	"math/rand"
	"sort"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/quiz"
)

// Vekeprøve: once a week the first gjentaking begins with a test, like an
// admission test. Every interval the player knows is asked once, upward,
// with all of them to choose from; nothing tells right or wrong until the
// end, and a question sounds at most weeklyTestPlays times. Then the
// score, beside last week's, and the board goes on to the due cards.
//
// Why: in gjentaking and Spel the feedback after every answer, the
// replays and the cards' own order help the ear; a test without them
// shows what the ear does alone, and a line of such tests, a week apart,
// shows the player (and a teacher) the learning itself, which a score
// in Spel cannot. Research: docs/learning-loop-research.md,
// recommendation 7. To take it out, make weeklyTestDue return false.

// weeklyTestPlays is how often a question of Vekeprøve may sound: once,
// and twice again.
const weeklyTestPlays = 3

// weeklyTestDays is how long after one Vekeprøve the next is due.
const weeklyTestDays = 7

// weeklyTest is a Vekeprøve while it is taken.
type weeklyTest struct {
	running bool
	shapes  []int  // the intervals asked, in the order asked
	at      int    // the question now asked, in shapes
	right   []bool // per question answered, told at the end only
	chosen  []int  // per question answered: the interval chosen
	// after it, for the board: it is over, and last week's score
	done    bool
	last    drill.WeeklyTest
	hadLast bool
}

// weeklyTestShapes are the intervals the test asks: every interval with
// a card in the treble clef that is told apart by ear.
func (g *core) weeklyTestShapes() []int {
	var out []int
	for _, s := range g.Cards.Known(drill.KindInterval, false, false) {
		if s < drill.Heard {
			out = append(out, s)
		}
	}
	return out
}

// weeklyTestDue reports whether a Vekeprøve is waiting: a week since the
// last, and at least two intervals known, so there is a choice.
func (g *core) weeklyTestDue() bool {
	return len(g.weeklyTestShapes()) >= 2 &&
		g.Progress.WeeklyTestDue(drill.Now(), weeklyTestDays)
}

// startWeeklyTest begins the test in a gjentaking session.
func (g *Game) startWeeklyTest() {
	shapes := g.weeklyTestShapes()
	rand.Shuffle(len(shapes), func(i, j int) {
		shapes[i], shapes[j] = shapes[j], shapes[i]
	})
	g.weeklyTest = weeklyTest{running: true, shapes: shapes}
	g.reviewTotal = len(shapes)
	// its own record, so a test does not set gjentaking's
	g.juice.key = "weeklyTest"
	g.juice.Best = g.Progress.Scores[g.juice.key]
	g.askWeeklyTest()
}

// askWeeklyTest asks the test's next interval, upward.
func (g *Game) askWeeklyTest() {
	t := &g.weeklyTest
	g.setKind(quiz.Asked{Kind: drill.KindInterval})
	g.style, g.reviewBass = drill.StyleUp, false
	g.Screen = commons.ScreenExercise
	choices := append([]int(nil), t.shapes...)
	sort.Ints(choices)
	g.lesson = drill.Lesson{Title: "Vekeprøve", Keys: true,
		Style: drill.StyleUp, Choices: choices}
	g.enabled = make([]bool, len(choices))
	for i := range g.enabled {
		g.enabled[i] = true
	}
	g.buttons = g.choiceButtons()
	for i, s := range choices {
		if s == t.shapes[t.at] {
			g.ask(i)
		}
	}
}

// answerWeeklyTest takes an answer without a word, a colour or a sound
// of whether it was right, and asks the next question at once.
func (g *Game) answerWeeklyTest(choice int) {
	t := &g.weeklyTest
	g.answered = true
	g.chosen = choice
	right := choice == g.q.choice
	t.right = append(t.right, right)
	t.chosen = append(t.chosen, g.lesson.Choices[choice])
	g.record()
	t.at++
	if t.at < len(t.shapes) {
		g.askWeeklyTest()
		return
	}
	g.endWeeklyTest()
}

// endWeeklyTest keeps the score and shows it on the board: the
// answers, now told, the points for them and the right ones counted to
// the day's goal and the streak.
func (g *Game) endWeeklyTest() {
	t := &g.weeklyTest
	g.results = t.right
	g.total = len(t.right)
	g.right = 0
	for _, r := range t.right {
		if r {
			g.right++
		}
	}
	t.last, t.hadLast = g.Progress.LastWeeklyTest()
	answers := make([]drill.WeeklyTestAnswer, len(t.chosen))
	for i, c := range t.chosen {
		answers[i] = drill.WeeklyTestAnswer{Asked: t.shapes[i],
			Chosen: c}
	}
	g.Progress.RecordWeeklyTest(answers)
	g.gainQuiet(praise.BasePoints*g.right, look.ScreenWidth/2, 300,
		look.Seconds())
	t.running, t.done = false, true
	g.scheduleReminder()
	g.endRun(commons.ScreenReviewDone)
	// after the board is up, as endRun hushes: «Dagens mål!» and a
	// new medal may be said over it
	for i, r := range t.right {
		g.countMastery(drill.KindInterval, t.shapes[i], false, r)
		g.counted(r)
	}
}

// playWeeklyTestAnswer plays question i of the test again: asked anew
// on a root of its own, and answered as it was.
func (g *Game) playWeeklyTestAnswer(i int) {
	t := &g.weeklyTest
	index := func(shape int) int {
		for j, s := range g.lesson.Choices {
			if s == shape {
				return j
			}
		}
		return 0
	}
	g.Voice.Hush()
	g.askOn(index(t.shapes[i]), -1)
	g.answered, g.chosen = true, index(t.chosen[i])
	if !t.right[i] {
		g.startCompare() // right, yours, right, named as they sound
	}
}

// weeklyTestReplay reports whether the question may sound again.
func (g *Game) weeklyTestReplay() bool {
	return !g.weeklyTest.running || g.replays < weeklyTestPlays-1
}

// sessionAnswered is how many questions of the lesson or session are
// answered; in Vekeprøve that is counted apart, as its answers are told
// only at the end.
func (g *Game) sessionAnswered() int {
	if g.weeklyTest.running {
		return g.weeklyTest.at
	}
	return len(g.results)
}
