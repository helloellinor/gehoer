package game

import (
	"gehoer/internal/renderer"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A small control layer over drawButton / drawPuffy / drawShape. A page
// states its intent (neutral, right, wrong, ...) and the styling —
// cushion vs flat, colour, hover, press — is chosen here, once, not
// re-derived from colour constants at every call site.

// Standard control sizes, so every page's buttons are one size.
// controlH is a dock control (Spel om att, Neste); optionH is an
// answer/option in a panel. They match the exercise screen.
const (
	controlH = 100
	optionH  = controlH / fourth // a fourth under: 74.9
)

// mood is the stance a pressable takes right now; it picks the styling.
// Like a verb's grammatical mood, it is a small, closed set of stances.
type mood int

const (
	neutral    mood = iota // the normal, resting control
	primary                // the confirming control (e.g. Neste)
	indicative             // pointed out, stating a fact: the star yellow
	right                  // the correct answer, revealed
	wrong                  // a wrong answer, revealed
	disabled               // not pressable now
)

// moodColour is the foreground colour of a mood, for anything drawn in
// it — a control's text, a note, a staff line. In this world anything
// can carry a mood, not only buttons.
func moodColour(m mood) rl.Color {
	switch m {
	case indicative:
		// the base yellow; its light/dark shades are kept for octave
		return colStar
	case right:
		return colRight
	case wrong:
		return colWrong
	case disabled:
		return colFaint
	}
	return colInk // neutral and primary read as ink in the foreground
}

// renderColour converts an rl colour to an engraver colour, so a mood
// (moodColour) can paint staff lines and noteheads too.
func renderColour(c rl.Color) renderer.Color {
	return renderer.Color{R: c.R, G: c.G, B: c.B, A: 255}
}

// pressable draws a control in its mood: always a cushion, with the
// right colour, hover and press. Pair it with pressed(b) for the tap.
func (g *Game) pressable(b button, m mood) {
	b.onPanel = true // a pressable is a cushion, never flat on paper
	if b.corners == (corners{}) {
		// follow the screen's rounded corners at the edges, small away
		b.corners = screenCorners(b.rect)
	}
	fill, ink, active := colButton, colInk, true
	switch m {
	case primary:
		fill, ink = colInkFill, colOnInk
	case indicative:
		fill, ink = colStar, colOnStar
	case right:
		fill, ink = colRight, colWhite
	case wrong:
		fill, ink = colWrong, colWhite
	case disabled:
		fill, ink, active = colOff, colFaint, false
	}
	g.drawButton(b, fill, ink, active)
}

// panel draws a rounded surface that hosts controls, and returns its
// inner area, inset by the standard gap.
func (g *Game) panel(r rl.Rectangle) rl.Rectangle {
	round := corners{panelRound, panelRound, panelRound, panelRound}
	drawShape(r, round, colButton)
	return rl.NewRectangle(r.X+pad, r.Y+pad, r.Width-2*pad, r.Height-2*pad)
}

// dock draws the bottom bar that holds a page's controls, h tall, with
// its top corners rounded and its foot to the screen edge. It returns
// the inner area.
func (g *Game) dock(h float32) rl.Rectangle {
	r := rl.NewRectangle(0, ScreenHeight-h, ScreenWidth, h)
	// top rounded into the page, foot hugging the screen's corners
	o := corner()
	drawShape(r, corners{panelRound, panelRound, o, o}, headColour())
	return rl.NewRectangle(r.X+pad, r.Y+pad, r.Width-2*pad, r.Height-2*pad)
}

// row splits a rectangle into n control rects of equal width, a pad
// between them. Use it to lay a line of pressables in a panel or dock.
func row(r rl.Rectangle, n int) []rl.Rectangle {
	w := (r.Width - float32(n-1)*pad) / float32(n)
	out := make([]rl.Rectangle, n)
	for i := range out {
		x := r.X + float32(i)*(w+pad)
		out[i] = rl.NewRectangle(x, r.Y, w, r.Height)
	}
	return out
}
