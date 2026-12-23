package game

import (
	"fmt"

	"gehoer/internal/commons"
	"gehoer/internal/look"
	"gehoer/internal/scoreboard"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The game's side of the boards that end a run, which are a package of
// their own (internal/scoreboard): what they are given to show, what is
// said and celebrated on them, and where they lead.

// endRun ends the run and shows its score board on screen s.
func (g *Game) endRun(s commons.Screen) {
	now := look.Seconds()
	g.board.Show(g.result(s), now)
	g.stage.Clear() // the board starts clean
	// and quiet: nothing left of the last question is said or played
	// over it
	g.Voice.CancelTimed()
	g.Voice.Hush()
	g.compare = nil
	g.Player.Stop()
	g.schedule = g.schedule[:0]
	g.Screen = s
	if g.juice.Record {
		gold := []rl.Color{look.Star, look.Shade(look.Star, 1.3)}
		g.stage.Burst(rl.NewVector2(look.ScreenWidth/2, 300), 36, gold,
			now+0.6, g.Pop)
	}
}

// result is the run that has just ended, for the board on screen s.
func (g *Game) result(s commons.Screen) scoreboard.Result {
	r := scoreboard.Result{
		Run:       g.juice.Run,
		XPStart:   g.juice.xpStart,
		Right:     g.right,
		Total:     g.total,
		Percent:   g.percent(),
		Answers:   g.results,
		Questions: g.sessionSize(),
		BestCombo: g.juice.bestCombo,
		HasNext:   g.hasNextLesson(),
	}
	if s == commons.ScreenResult {
		r.Heading = fmt.Sprintf("%s %d: %s",
			g.Programs[g.program].Title, g.lessonNo+1,
			g.lesson.Title)
	}
	if t := &g.weeklyTest; t.done {
		r.Test = &scoreboard.Test{Asked: t.shapes, Chosen: t.chosen,
			Last: t.last, HadLast: t.hadLast}
	}
	if s == commons.ScreenGameOver {
		r.Game = scoreboard.Game{Level: g.blitz.level + 1,
			Right: g.blitz.rights, Fresh: g.blitz.fresh}
		if best := g.Progress.BestLevel; best > 0 {
			r.Game.Collected = blitzChoices(best - 1)
		}
	}
	return r
}

// tickBoard moves the board, and says what happened on it.
func (g *Game) tickBoard() {
	e := g.board.Tick(look.Seconds())
	if e.NewRank != "" {
		// its name, with sparks and a buzz as he says it
		st := voice.Style{Color: look.Star, Size: 40}
		g.speak(e.NewRank+"!", st, func() {
			g.flashBurst(30, look.Star, look.Shade(look.Star, 1.3))
		})
	}
	for _, l := range e.Closing {
		g.say(l) // low and slow
	}
}

// drawBoard draws the board of the screen shown.
func (g *Game) drawBoard() { g.board.Draw(look.Seconds()) }

// updateBoard goes where the player chose on the board.
func (g *Game) updateBoard() {
	switch g.board.Update(look.Seconds()) {
	case scoreboard.GoHome:
		g.Voice.Hush()
		g.Screen = commons.ScreenHome
	case scoreboard.Again:
		switch g.Screen {
		case commons.ScreenResult:
			g.startLesson(g.program, g.lessonNo)
		case commons.ScreenReviewDone:
			g.startReview()
		case commons.ScreenGameOver:
			g.startBlitz()
		}
	case scoreboard.NextLesson:
		g.startLesson(g.program, g.lessonNo+1)
	case scoreboard.SeeAnswers:
		g.Screen = commons.ScreenWeeklyTestAnswers
		if i := g.board.Lit; i >= 0 {
			g.playWeeklyTestAnswer(i)
		}
	}
}

// drawWeeklyTestAnswers draws the answers of a Vekeprøve.
func (g *Game) drawWeeklyTestAnswers() { g.board.DrawAnswers() }

// updateWeeklyTestAnswers plays the answer pressed, or goes back to the
// board.
func (g *Game) updateWeeklyTestAnswers() {
	g.soundSchedule() // a row's tones, as they come
	if g.backPressed() {
		g.Voice.Hush()
		g.Player.Stop()
		g.schedule = g.schedule[:0]
		g.compare = nil
		g.Screen = commons.ScreenReviewDone // back to the board
		return
	}
	if i := g.board.UpdateAnswers(); i >= 0 {
		g.playWeeklyTestAnswer(i)
	}
}
