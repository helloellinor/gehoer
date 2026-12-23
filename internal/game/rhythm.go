package game

import (
	"gehoer/internal/drill"
)

// The game's side of the rhythm exercise, which is a package of its
// own (internal/rhythm): thin bridges that hand it what is the game's
// (the schedule of tones, the lesson open, the tally). The frame it
// is drawn in, menuFrame, is the menu pages' too (menupages.go).

// startRhythm begins lesson n of program p (p < 0: free practice).
func (g *Game) startRhythm(p, n int, listen bool) {
	g.schedule = g.schedule[:0]
	g.program, g.lessonNo = p, n
	// the kind asked last stays, but no answers lie on a circle now: what
	// is flashed here stands where the staff is without one
	g.setKind(g.kind, false, false, false)
	g.rhythmPage.Start(p, n, listen)
}

// askRhythmCard asks a rhythm card in gjentaking. When the click
// begins anew, no tone of the card before is left to sound.
func (g *Game) askRhythmCard(id string, c drill.RhythmCard) {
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
