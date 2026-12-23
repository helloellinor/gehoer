package game

import (
	"gehoer/internal/drill"
	"gehoer/internal/quiz"
)

// The game's side of the rhythm exercise, which is a package of its
// own (internal/rhythm): thin bridges that hand it what is the game's
// (the schedule of tones, the lesson open, the tally). The frame it
// is drawn in, menuFrame, is the menu pages' too (menupages.go).

// startRhythm begins lesson n of program p (p < 0: free practice).
func (g *Game) startRhythm(p, n int, listen bool) {
	g.schedule = g.schedule[:0]
	g.program, g.lessonNo = p, n
	g.leaveCircle()
	g.rhythmPage.Start(p, n, listen)
}

// leaveCircle forgets that the question before lay on the circle of
// fifths, or was read. Rhythm is no kind of the question screen, so the
// kind asked last stays, plain, and circle() does not answer for a
// screen that has gone.
func (g *Game) leaveCircle() {
	g.setKind(quiz.Asked{Kind: g.kind})
}

// askRhythmCard asks a rhythm card in gjentaking. When the click
// begins anew, no tone of the card before is left to sound.
func (g *Game) askRhythmCard(id string, c drill.RhythmCard) {
	g.leaveCircle()
	if !g.rhythmPage.AskCard(id, c) {
		g.schedule = g.schedule[:0]
	}
}

// updateRhythm runs the rhythm screen, and in gjentaking counts the
// card answered and goes on to the next when Neste is pressed.
func (g *Game) updateRhythm() {
	next, right := g.rhythmPage.Update()
	if !next {
		return
	}
	g.results = append(g.results, right)
	g.asked++
	if right {
		g.right++
	}
	g.nextReview()
}

// drawRhythm draws the rhythm screen.
func (g *Game) drawRhythm() { g.rhythmPage.Draw() }

// PreviewRhythm opens a rhythm lesson of stage st at its step: asked,
// or answered with one stroke out of time. The click stands still.
func (g *Game) PreviewRhythm(st, step int, answered bool) {
	for p, prog := range g.Programs {
		if prog.Kind == drill.KindRhythm && prog.Stage == st {
			g.startRhythm(p, step, false)
		}
	}
	g.rhythmPage.Preview(st, answered)
}
