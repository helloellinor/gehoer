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
//
// They are functions and not the Game's methods, since they are no part of
// playing: each takes the game and leaves it standing in its state. Only
// the tools and the tests call them.

// PreviewHome goes back to the home screen.
func PreviewHome(g *Game) {
	g.Screen, g.HomeGroup, g.AtPerformance = commons.ScreenHome, -1, false
}

// PreviewRecord gives the preview a record, some points and cards that are
// due, for the home cards. It opens no page: the game begins on home.
func PreviewRecord(g *Game) { g.homePage.Preview() }

// PreviewGroup opens the page of home group i.
func PreviewGroup(g *Game, i int) {
	g.Screen, g.HomeGroup, g.AtPerformance = commons.ScreenHome, -1, false
	g.openGroup(i)
}

// PreviewProgram opens the lesson list of the first program.
func PreviewProgram(g *Game) {
	g.program, g.Group = 0, 0
	g.lessonListPage.Preview(g.program)
	g.Screen = commons.ScreenProgram
}

// PreviewCircleList opens the circle's lesson list.
func PreviewCircleList(g *Game) {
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
func PreviewStats(g *Game) {
	g.statsPage.Preview()
	g.Screen = commons.ScreenStats
}

// PreviewCollection opens the collection with some medals won.
func PreviewCollection(g *Game) {
	g.collectionPage.Preview()
	g.Screen = commons.ScreenCollection
}

// PreviewSettings opens the settings page.
func PreviewSettings(g *Game) { g.Screen = commons.ScreenSettings }

// PreviewGame opens the game halfway into a run, with the clock half gone.
func PreviewGame(g *Game) {
	g.startBlitz()
	b := &g.q.blitz
	b.Level, b.Rights, b.Lives = 2, 14, 2
	g.setBlitzLevel()
	g.streak, g.juice.Score, g.juice.shown = 3, 1240, 1240
	g.newQuestion()
	g.q.unlockAt = look.Seconds() - g.q.timeLimit()/2
}

// PreviewGameRight answers the question right.
func PreviewGameRight(g *Game) {
	g.q.unlockAt = 0
	g.answer(g.q.Choice)
}

// PreviewStreak sets the run of right answers in a row: the combo.
func PreviewStreak(g *Game, n int) { g.streak = n }

// PreviewCombo opens the game with the combo at ×c: 2 bronze, 3
// silver, 4 gold, 5 diamond.
func PreviewCombo(g *Game, c int) {
	PreviewGame(g)
	g.streak = praise.ComboSteps[c-2]
}

// PreviewGameWrong answers the question wrong, with the nearest other choice.
func PreviewGameWrong(g *Game) {
	g.q.unlockAt = 0
	wrong := (g.q.Choice + 1) % len(g.q.lesson.Choices)
	for i := range g.q.lesson.Choices {
		if i != g.q.Choice && g.q.enabled[i] {
			wrong = i
			break
		}
	}
	g.answer(wrong)
	// as the flash stands, written out
	g.flashWords(g.Tr("Høyr skilnaden"),
		voice.Style{Color: look.Ink, Size: 32}, look.Seconds()-1)
	if g.comparison.playing() {
		for _, t := range g.q.Tones {
			// as the right one sounds in the comparison
			g.piano.light(run.Event{Midi: t.Midi}, g.pianoRange(),
				look.Seconds()+5)
		}
	}
}

// PreviewGameLastWrong is the game's last life answered wrong: the
// difference is played, and Neste ends the run.
func PreviewGameLastWrong(g *Game) {
	PreviewGame(g)
	g.q.blitz.Lives = 1
	PreviewGameWrong(g)
}

// PreviewGameOver ends the run.
func PreviewGameOver(g *Game) {
	g.q.blitz.Lives = 0
	g.blitzNext()
	g.board.Skip(1.6)
}

// PreviewGameOverShort makes the run on the board end a little short of
// the record.
func PreviewGameOverShort(g *Game) { g.board.PreviewNearly() }

// PreviewResult shows a finished lesson's result, passed, with points.
func PreviewResult(g *Game) {
	g.startLesson(0, 1)
	g.endRun(commons.ScreenResult)
	g.board.PreviewLesson()
}

// PreviewReview opens a gjentaking session with two cards answered.
func PreviewReview(g *Game) {
	// this week's Vekeprøve taken: the cards, not the test
	g.Progress.WeeklyTests = []drill.WeeklyTest{{Day: drill.Today()}}
	g.startReview()
	// a rhythm card is struck, on a page of its own
	if g.Screen != commons.ScreenExercise {
		return
	}
	g.q.unlockAt = 0
	g.answer(g.q.Choice)
	g.next()
	if g.Screen != commons.ScreenExercise {
		return
	}
	g.q.unlockAt = 0
	g.answer((g.q.Choice + 1) % len(g.q.lesson.Choices))
}

// PreviewReviewDone plays the session to its end, mostly right, and shows
// its score board once it has counted.
func PreviewReviewDone(g *Game) {
	g.Progress.WeeklyTests = []drill.WeeklyTest{{Day: drill.Today()}}
	g.startReview()
	for i := 0; g.Screen == commons.ScreenExercise; i++ {
		g.q.unlockAt = 0
		c := g.q.Choice
		if i == 3 {
			c = (c + 1) % len(g.q.lesson.Choices)
		}
		g.answer(c)
		g.next()
	}
	g.board.Skip(3)
}

// PreviewWeeklyTest opens a Vekeprøve with its first question answered.
func PreviewWeeklyTest(g *Game) {
	for s := drill.Min2; s <= drill.Octave; s++ {
		c := drill.Card{Kind: drill.KindInterval, Shape: s}
		g.Cards.Introduce(c)
	}
	g.Progress.WeeklyTests = nil // due, whatever was taken before
	g.startReview()
	g.q.unlockAt = 0
	g.answer(g.q.Choice)
}

// PreviewWeeklyTestBoard takes a Vekeprøve on every interval, three
// of them missed, and shows its board (cmd/preview).
func PreviewWeeklyTestBoard(g *Game) {
	for s := drill.Min2; s <= drill.Octave; s++ {
		c := drill.Card{Kind: drill.KindInterval, Shape: s}
		g.Cards.Introduce(c)
	}
	g.Progress.WeeklyTests = nil // due, whatever was taken before
	g.startReview()
	for i := 0; g.q.weeklyTest.Running; i++ {
		g.q.unlockAt = 0
		c := g.q.Choice
		if i%4 == 1 { // a miss, now and then
			c = (c + 1) % len(g.q.lesson.Choices)
		}
		g.answer(c)
	}
	g.board.Skip(3)
}

// PreviewWeeklyTestAnswers shows that test's answers, «Sjå svara».
func PreviewWeeklyTestAnswers(g *Game) {
	PreviewWeeklyTestBoard(g)
	g.Voice.Hush()
	g.stage.Clear()
	g.Screen = commons.ScreenWeeklyTestAnswers
}
