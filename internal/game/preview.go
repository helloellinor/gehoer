package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/run"
	"gehoer/internal/voice"
)

// The states cmd/preview draws the game in, set up without playing: the
// pages, Spel, gjentaking with Vekeprøve, and the boards that end a run.
// The lessons, kind by kind, are in preview_kinds.go. A page or a board
// that is a package of its own makes up what it shows itself, and the
// game only opens it.

// PreviewHome goes back to the home screen.
func (g *Game) PreviewHome() {
	g.Screen, g.HomeGroup, g.AtPerformance = commons.ScreenHome, -1, false
}

// PreviewRecord gives the preview a record, some points and cards that are
// due, for the home cards. It opens no page: the game begins on home.
func (g *Game) PreviewRecord() { g.homePage.Preview() }

// PreviewGroup opens the page of home group i.
func (g *Game) PreviewGroup(i int) {
	g.Screen, g.HomeGroup, g.AtPerformance = commons.ScreenHome, -1, false
	g.openGroup(i)
}

// PreviewProgram opens the lesson list of the first program.
func (g *Game) PreviewProgram() {
	g.program, g.Group = 0, 0
	g.lessonListPage.Preview(g.program)
	g.Screen = commons.ScreenProgram
}

// PreviewCircleList opens the circle's lesson list.
func (g *Game) PreviewCircleList() {
	for p, prog := range g.Programs {
		if prog.Circle {
			g.program = p
		}
	}
	for i, gr := range g.Groups {
		if gr.Circle {
			g.Group = i
		}
	}
	g.Screen = commons.ScreenProgram
}

// PreviewStats fills the log with made-up answers and opens the page.
func (g *Game) PreviewStats() {
	g.statsPage.Preview()
	g.Screen = commons.ScreenStats
}

// PreviewCollection opens the collection with some medals won.
func (g *Game) PreviewCollection() {
	g.collectionPage.Preview()
	g.Screen = commons.ScreenCollection
}

// PreviewSettings opens the settings page.
func (g *Game) PreviewSettings() { g.Screen = commons.ScreenSettings }

// PreviewGame opens the game halfway into a run, with the clock half gone.
func (g *Game) PreviewGame() {
	g.startBlitz()
	g.blitz.Level, g.blitz.Rights, g.blitz.Lives = 2, 14, 2
	g.setBlitzLevel()
	g.streak, g.juice.Score, g.juice.shown = 3, 1240, 1240
	g.newQuestion()
	g.unlockAt = look.Seconds() - g.timeLimit()/2
}

// PreviewGameRight answers the question right.
func (g *Game) PreviewGameRight() {
	g.unlockAt = 0
	g.answer(g.q.Choice)
}

// PreviewStreak sets the run of right answers in a row: the combo.
func (g *Game) PreviewStreak(n int) { g.streak = n }

// PreviewCombo opens the game with the combo at ×c: 2 bronze, 3
// silver, 4 gold, 5 diamond.
func (g *Game) PreviewCombo(c int) {
	g.PreviewGame()
	g.streak = praise.ComboSteps[c-2]
}

// PreviewGameWrong answers the question wrong, with the nearest other choice.
func (g *Game) PreviewGameWrong() {
	g.unlockAt = 0
	wrong := (g.q.Choice + 1) % len(g.lesson.Choices)
	for i := range g.lesson.Choices {
		if i != g.q.Choice && g.enabled[i] {
			wrong = i
			break
		}
	}
	g.answer(wrong)
	// as the flash stands, written out
	g.flashWords("Høyr skilnaden", voice.Style{Color: look.Ink, Size: 32},
		look.Seconds()-1)
	if g.compare != nil {
		for _, t := range g.q.Tones {
			// as the right one sounds in the comparison
			g.light(run.Event{Midi: t.Midi}, look.Seconds()+5)
		}
	}
}

// PreviewGameLastWrong is the game's last life answered wrong: the
// difference is played, and Neste ends the run.
func (g *Game) PreviewGameLastWrong() {
	g.PreviewGame()
	g.blitz.Lives = 1
	g.PreviewGameWrong()
}

// PreviewGameOver ends the run.
func (g *Game) PreviewGameOver() {
	g.blitz.Lives = 0
	g.blitzNext()
	g.board.Skip(1.6)
}

// PreviewGameOverShort makes the run on the board end a little short of
// the record.
func (g *Game) PreviewGameOverShort() {
	r := &g.board.Result.Run
	r.Record, r.Best = false, r.Score+150
}

// PreviewResult shows a finished lesson's result, passed, with points.
func (g *Game) PreviewResult() {
	g.startLesson(0, 1)
	g.right, g.total = 9, 10
	g.juice.Score, g.juice.Best = 820, 1100
	g.results = []bool{true, true, true, false, true, true, true, true,
		true, true}
	g.juice.bestCombo = 6
	g.endRun(commons.ScreenResult)
	g.board.Skip(3)
}

// PreviewReview opens a gjentaking session with two cards answered.
func (g *Game) PreviewReview() {
	// this week's Vekeprøve taken: the cards, not the test
	g.Progress.WeeklyTests = []drill.WeeklyTest{{Day: drill.Today()}}
	g.startReview()
	g.unlockAt = 0
	g.answer(g.q.Choice)
	g.next()
	g.unlockAt = 0
	g.answer((g.q.Choice + 1) % len(g.lesson.Choices))
}

// PreviewReviewDone plays the session to its end, mostly right, and shows
// its score board once it has counted.
func (g *Game) PreviewReviewDone() {
	g.Progress.WeeklyTests = []drill.WeeklyTest{{Day: drill.Today()}}
	g.startReview()
	for i := 0; g.Screen == commons.ScreenExercise; i++ {
		g.unlockAt = 0
		c := g.q.Choice
		if i == 3 {
			c = (c + 1) % len(g.lesson.Choices)
		}
		g.answer(c)
		g.next()
	}
	g.board.Skip(3)
}

// PreviewWeeklyTest opens a Vekeprøve with its first question answered.
func (g *Game) PreviewWeeklyTest() {
	for s := drill.Min2; s <= drill.Octave; s++ {
		c := drill.Card{Kind: drill.KindInterval, Shape: s}
		g.Cards.Introduce(c)
	}
	g.Progress.WeeklyTests = nil // due, whatever was taken before
	g.startReview()
	g.unlockAt = 0
	g.answer(g.q.Choice)
}

// PreviewWeeklyTestBoard takes a Vekeprøve on every interval, three
// of them missed, and shows its board (cmd/preview).
func (g *Game) PreviewWeeklyTestBoard() {
	for s := drill.Min2; s <= drill.Octave; s++ {
		c := drill.Card{Kind: drill.KindInterval, Shape: s}
		g.Cards.Introduce(c)
	}
	g.Progress.WeeklyTests = nil // due, whatever was taken before
	g.startReview()
	for i := 0; g.weeklyTest.Running; i++ {
		g.unlockAt = 0
		c := g.q.Choice
		if i%4 == 1 { // a miss, now and then
			c = (c + 1) % len(g.lesson.Choices)
		}
		g.answer(c)
	}
	g.board.Skip(3)
}

// PreviewWeeklyTestAnswers shows that test's answers, «Sjå svara».
func (g *Game) PreviewWeeklyTestAnswers() {
	g.PreviewWeeklyTestBoard()
	g.Screen = commons.ScreenWeeklyTestAnswers
}
