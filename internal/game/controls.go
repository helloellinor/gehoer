package game

import (
	"gehoer/internal/look"
	"gehoer/internal/material"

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
	optionH  = controlH / look.Fourth // a fourth under: 74.9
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

// pressable draws a control in its mood: always a cushion, with the
// right colour, hover and press. Pair it with pressed(b) for the tap.
func (g *Game) pressable(b button, m mood) {
	b.OnPanel = true // a pressable is a cushion, never flat on paper
	if b.Corners == (look.Corners{}) {
		// follow the screen's rounded corners at the edges, small away
		b.Corners = look.ScreenCorners(b.Rect)
	}
	fill, ink, active := look.ButtonFill, look.Ink, true
	switch m {
	case primary:
		fill, ink = look.InkFill, look.OnInk
	case indicative:
		fill, ink = look.Star, look.OnStar
	case right:
		fill, ink = look.Right, look.White
	case wrong:
		fill, ink = look.Wrong, look.White
	case disabled:
		fill, ink, active = look.OffFill, look.Faint, false
	}
	g.drawButton(b, fill, ink, active)
}

// panel draws a rounded surface that hosts controls, and returns its
// inner area, inset by the standard gap.
func (g *Game) panel(r rl.Rectangle) rl.Rectangle {
	round := look.Corners{panelRound, panelRound, panelRound, panelRound}
	look.DrawShape(r, round, look.ButtonFill)
	return rl.NewRectangle(r.X+look.Pad, r.Y+look.Pad, r.Width-2*look.Pad, r.Height-2*look.Pad)
}

// dock draws the bottom bar that holds a page's controls, h tall, with
// its top corners rounded and its foot to the screen edge. It returns
// the inner area.
func (g *Game) dock(h float32) rl.Rectangle {
	r := rl.NewRectangle(0, look.ScreenHeight-h, look.ScreenWidth, h)
	// top rounded into the page, foot hugging the screen's corners
	o := look.Corner()
	look.DrawShape(r, look.Corners{panelRound, panelRound, o, o}, material.HeadColour())
	return rl.NewRectangle(r.X+look.Pad, r.Y+look.Pad, r.Width-2*look.Pad, r.Height-2*look.Pad)
}

// row splits a rectangle into n control rects of equal width, a pad
// between them. Use it to lay a line of pressables in a panel or dock.
func row(r rl.Rectangle, n int) []rl.Rectangle {
	w := (r.Width - float32(n-1)*look.Pad) / float32(n)
	out := make([]rl.Rectangle, n)
	for i := range out {
		x := r.X + float32(i)*(w+look.Pad)
		out[i] = rl.NewRectangle(x, r.Y, w, r.Height)
	}
	return out
}
