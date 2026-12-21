package game

import (
	"gehoer/internal/drill"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The game's side of the rhythm exercise, which is a package of its
// own (internal/rhythm): thin bridges that hand it what is the game's
// (the schedule of tones, the lesson open, the tally), and the frame
// it is drawn in.

// startRhythm begins lesson n of program p (p < 0: free practice).
func (g *Game) startRhythm(p, n int, listen bool) {
	g.schedule = g.schedule[:0]
	g.program, g.lessonNo = p, n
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

// menuFrame is the frame of a menu page, as the rhythm page asks for
// it (rhythm.Frame): the room under the title, the title and the way
// back, and the keys.
type menuFrame struct{ *core }

// Area is the room under the title: on a phone the menu's, on the Mac
// from the first row's top to the margin.
func (f menuFrame) Area() rl.Rectangle {
	if look.Touch {
		return menuArea()
	}
	return rl.NewRectangle(look.Margin, macRowTop,
		look.ScreenWidth-2*look.Margin,
		look.ScreenHeight-macRowTop-look.Margin)
}

// DrawHeader draws the title: on a phone in the menu's header, with
// its back button; on the Mac in the top left, the esc button under.
func (f menuFrame) DrawHeader(title string) {
	if look.Touch {
		f.drawMenuHeader(title, "", true)
		return
	}
	ty := macTitleY(f.TitleFont, macMenuTitle)
	f.Title(title, look.Margin, ty, macMenuTitle, look.Ink)
	f.drawEscUnder(look.Margin, macMenuEscY(f.TitleFont))
}

// BackPressed reports whether the way back is asked.
func (f menuFrame) BackPressed() bool { return f.backPressed() }

// KeyHit reports whether key k went down this frame (keyHit).
func (f menuFrame) KeyHit(k int32) bool { return keyHit(k) }
