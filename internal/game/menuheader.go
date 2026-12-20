package game

import (
	"gehoer/internal/control"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// drawMenuHeader draws the top panel of a menu on a phone: the back button
// (when there is somewhere to go back to), the title with a line under it,
// and the stars in the top right corner.
func (g *core) drawMenuHeader(title, sub string, back bool) {
	headerSub = sub
	h := menuHeader()
	look.DrawShape(h.panel, h.corners, material.HeadColour())
	x := menuArea().X + float32(28)
	if back {
		b := backButton
		b.OnPanel = true
		control.Draw(g, b, look.ButtonFill, look.Ink, true)
		x = h.titleX
	}
	right := look.ScreenWidth - look.Pad
	// smaller until it fits beside the back button, never cut off; kept on
	// the same middle
	ts := headTitleSize()
	for ts > 16 && g.WidthIn(g.TitleFont, g.Tr(title), ts) > right-x {
		ts--
	}
	g.Title(title, x, h.titleY+(headTitleSize()-ts)*look.TextScale()/2, ts, look.Ink)
	subX, subY := x, h.titleY+headTitleSize()*look.TextScale()+titleGap
	if look.Portrait() {
		subX, subY = h.subX, h.subY
	}
	g.Wrapped(sub, subX, subY, subSize, right-subX, look.Muted)
}

// menuHeader is the header of the pages behind the home screen: the lesson
// lists, the statistics, the settings. They show no stars, so upright the
// title stands in the row, beside the back button, and the bar is lower;
// the line under the title runs under both.
func menuHeader() headerLayout {
	h := header(false)
	h.stars = control.Button{}
	if !look.Portrait() {
		return h
	}
	b := h.back.Rect
	ts := look.TextScale()
	h.titleX = b.X + b.Width + look.Pad
	h.titleY = b.Y + (b.Height-headTitleSize()*ts)/2
	h.subX, h.subY = margin2+28, b.Y+b.Height+titleGap
	h.panel.Height = b.Y + b.Height + look.Pad
	if headerSub != "" {
		lines := float32(max(1, subLines(headerSub, subSize, look.ScreenWidth-look.Pad-h.subX)))
		h.panel.Height = h.subY + ((lines-1)*1.3+1)*subSize*ts + look.Pad
	}
	return h
}

// menuArea is the space for the menu tiles under the header. It keeps out of
// the camera hole, and leaves the same margin on the other side, so the grid
// stays centred on the screen.
func menuArea() rl.Rectangle { return menuAreaFrom(menuTop()) }

func menuAreaFrom(top float32) rl.Rectangle {
	full := rl.NewRectangle(margin2, top, look.ScreenWidth-2*margin2, look.ScreenHeight-top-margin2)
	a := clear(full)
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
