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
	h := menuHeader()
	look.DrawShape(h.panel, h.corners, material.HeadColour())
	b := backButton
	b.OnPanel = true
	control.Draw(g, b, look.ButtonFill, look.Ink, true)
	x := h.titleX
	right := look.ScreenWidth - look.Pad
	// smaller until it fits beside the back button, never cut off; kept on
	// the same middle
	ts := headTitleSize()
	for ts > 16 && g.WidthIn(g.TitleFont, g.Tr(title), ts) > right-x {
		ts--
	}
	g.Title(title, x, h.titleY+(headTitleSize()-ts)*look.TextScale()/2, ts, look.Ink)
}

// menuHeader is the header of the pages behind the home screen: the lesson
// lists, the statistics, the settings. They show no stars, so upright the
// title stands in the row, beside the back button, and the bar is lower.
func menuHeader() headerLayout {
	h := headerLayoutFor(false)
	h.stars = control.Button{}
	if !look.Portrait() {
		return h
	}
	b := h.back.Rect
	ts := look.TextScale()
	h.titleX = b.X + b.Width + look.Pad
	h.titleY = b.Y + (b.Height-headTitleSize()*ts)/2
	h.panel.Height = b.Y + b.Height + look.Pad
	return h
}

// menuArea is the space for the menu tiles under the header. It keeps out of
// the camera hole, and leaves the same margin on the other side, so the grid
// stays centred on the screen.
func menuArea() rl.Rectangle { return menuAreaFrom(menuTop()) }

func menuAreaFrom(top float32) rl.Rectangle {
	full := rl.NewRectangle(sideMargin, top, look.ScreenWidth-2*sideMargin, look.ScreenHeight-top-sideMargin)
	a := avoidCutout(full)
	in := max(a.X-full.X, (full.X+full.Width)-(a.X+a.Width))
	return rl.NewRectangle(full.X+in, top, full.Width-2*in, full.Height)
}

// menuTop is where a menu's content begins, under the header panel.
func menuTop() float32 {
	h := menuHeader()
	return h.panel.Y + h.panel.Height + look.Pad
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
