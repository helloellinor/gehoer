package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/run"
	"gehoer/internal/voice"
)

// The states cmd/preview draws the game in, set up without playing.

// PreviewStreak sets the run of right answers in a row: the combo.
func (g *Game) PreviewStreak(n int) { g.streak = n }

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

// PreviewFallingWrong is a lesson's falling interval answered wrong:
// yours stands under the right one (Sak 178).
func (g *Game) PreviewFallingWrong() {
	g.PreviewLesson()
	g.style = drill.StyleDown
	g.askOn(g.q.Choice, 24) // low: ledger lines by the heads (Sak 179)
	g.PreviewGameWrong()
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

// PreviewRecord gives the preview a record, some points and cards that are
// due, for the home cards. It opens no page: the game begins on home.
func (g *Game) PreviewRecord() { g.homePage.Preview() }

// PreviewLesson opens the lesson with the longest title, answered right.
func (g *Game) PreviewLesson() {
	g.startLesson(0, 8)
	g.unlockAt = 0
	g.answer(g.q.Choice)
}

// PreviewFreeEdit opens free practice editing which answers are in it, one
// of them switched off.
func (g *Game) PreviewFreeEdit() {
	g.startLesson(-1, 0)
	g.editing = true
	for i := range g.enabled {
		if i != g.q.Choice {
			g.toggle(i)
			break
		}
	}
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

// PreviewGameOverShort makes the run on the board end a little short of
// the record.
func (g *Game) PreviewGameOverShort() {
	r := &g.board.Result.Run
	r.Record, r.Best = false, r.Score+150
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

// PreviewWeeklyTestAnswers shows that test's answers, «Sjå svara».
func (g *Game) PreviewWeeklyTestAnswers() {
	g.PreviewWeeklyTestBoard()
	g.Screen = commons.ScreenWeeklyTestAnswers
}

// PreviewListen opens the first lesson for listening.
func (g *Game) PreviewListen() { g.startListen(0, 0) }

// PreviewInversion opens the first lesson of chords in inversion, answered
// right: the bonus asks for the root.
func (g *Game) PreviewInversion() {
	for p, pr := range g.Programs {
		if pr.Kind != drill.KindChord {
			continue
		}
		for n, l := range pr.Lessons {
			if l.Inverted {
				g.startLesson(p, n)
				g.unlockAt = 0
				g.answer(g.q.Choice)
				return
			}
		}
	}
}
