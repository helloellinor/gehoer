package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/drill"
)

// The game's side of the rhythm exercise, which is a package of its
// own (internal/rhythm): thin bridges that hand it what is the game's
// (the tones still to come, the lesson open, the tally). What it asks of
// the game round it is pageFrame (ownpages.go).

// startRhythm begins lesson n of program p (p < 0: free practice).
func (g *Game) startRhythm(p, n int, listen bool) {
	g.Timeline.Clear()
	g.openLesson(p, n)
	g.q.leaveCircle()
	g.rhythmPage.Start(p, n, listen)
}

// askRhythmCard asks a rhythm card in gjentaking. When the click
// begins anew, no tone of the card before is left to sound.
func (g *Game) askRhythmCard(id string, c drill.RhythmCard) {
	g.q.leaveCircle()
	if g.Screen != commons.ScreenRhythm {
		g.stage.Clear() // the words and points of the page before
	}
	if !g.rhythmPage.AskCard(id, c) {
		g.Timeline.Clear()
	}
}

// updateRhythm runs the rhythm screen, and in gjentaking counts the
// card answered and goes on to the next when Neste is pressed.
func (g *Game) updateRhythm() {
	if next, right := g.rhythmPage.Update(); next {
		g.rhythmCardDone(right)
	}
}

// drawRhythm draws the rhythm screen.
func (g *Game) drawRhythm() { g.rhythmPage.Draw() }
