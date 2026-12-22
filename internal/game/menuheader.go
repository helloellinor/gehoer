package game

import (
	"gehoer/internal/control"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// drawMenuHeader draws the top panel of a menu on a phone: the back button
// and the title.
func (g *core) drawMenuHeader(title string) {
	h := layMenuHeader(canvasNow(), headerOf(g.Screen))
	look.DrawShape(h.panel, h.corners, material.HeadColour())
	b := backButton
	b.OnPanel = true
	control.Draw(g, b, look.ButtonFill, look.Ink, true)
	x := h.titleX
	right := look.ScreenWidth - look.Pad
	// smaller until it fits beside the back button, never cut off; kept on
	// the same middle
	ts := h.titleSize
	for ts > 16 && g.WidthIn(g.TitleFont, g.Tr(title), ts) > right-x {
		ts--
	}
	y := h.titleY + (h.titleSize-ts)*look.TextScale()/2
	g.Title(title, x, y, ts, look.Ink)
}

// menuArea is the space for the menu tiles under the header.
func menuArea() rl.Rectangle {
	c := canvasNow()
	// every style of menu header is as high: only the title differs
	h := layMenuHeader(c, menuPageHeader)
	return c.menuRoom(h.bottom() + look.Pad)
}

// The Mac has no back button (Escape goes back): a page's title stands up
// in the top left corner, its capitals as far down from the top as the
// margin is in from the left.
// Larger since the back button came closer (Sak 98).
const macExerciseTitle = 46

// macMenuTitle is a major third over the exercise title: 57.96
const macMenuTitle = macExerciseTitle * look.MajorThird

// macTitleY is where to draw a title of the given size so its capitals
// begin at the margin.
func macTitleY(f rl.Font, size float32) float32 {
	return look.Margin - float32(rl.GetGlyphInfo(f, 'H').OffsetY)*size*look.TextScale()/float32(f.BaseSize)
}

// macMenuEscY is where a Mac menu page's back button stands: escGap
// under the title's capitals, the same on every page.
func macMenuEscY(f rl.Font) float32 {
	capH := rl.GetGlyphAtlasRec(f, 'H').Height * macMenuTitle *
		look.TextScale() / float32(f.BaseSize)
	return look.Margin + capH + escGap
}

// escGap is the air between the ink above the back button and its top.
const escGap = 16

// escH is the height of the Mac's small back button.
const escH = escGap * look.MajorTenth // a third over the octave: 40.3

// drawEscUnder draws the Mac's small back button at x, y, under a title
// and its line, with its key, esc, in its corner: not everyone knows
// Escape goes back. A press on it is taken as Escape (escButton).
func (g *core) drawEscUnder(x, y float32) {
	g.EscRect = rl.NewRectangle(x, y, 90, escH)
	control.Draw(g, control.Button{Rect: g.EscRect, Label: "‹", Key: "esc"},
		look.ButtonFill, look.Ink, true)
}
