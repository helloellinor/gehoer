package game

import (
	"gehoer/internal/control"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// drawPageHeader draws the title of a page behind home, and the way back:
// on a phone in a panel along the top, with the back button; on the Mac in
// the top left, the esc button under.
func (g *core) drawPageHeader(title string) {
	if !look.Touch {
		const size = layout.MacMenuTitle
		y := layout.MacTitleY(g.TitleFont, size, look.TextScale())
		g.Title(title, look.Margin, y, size, look.Ink)
		g.drawEsc()
		return
	}
	h := layout.LayMenuHeader(canvasNow(), headerOf(g.Screen))
	look.DrawShape(h.Panel, h.Corners, material.HeadColour())
	b := backButton
	b.OnPanel = true
	control.Draw(g, b, look.ButtonFill, look.Ink, true)
	x := h.TitleX
	right := look.ScreenWidth - look.Pad
	// smaller until it fits beside the back button, never cut off; kept on
	// the same middle
	ts := h.TitleSize
	for ts > 16 && g.WidthIn(g.TitleFont, g.Tr(title), ts) > right-x {
		ts--
	}
	y := h.TitleY + (h.TitleSize-ts)*look.TextScale()/2
	g.Title(title, x, y, ts, look.Ink)
}

// menuArea is the space for the menu tiles under the header.
func menuArea() rl.Rectangle {
	c := canvasNow()
	// every style of menu header is as high: only the title differs
	h := layout.LayMenuHeader(c, layout.MenuPageHeader)
	return c.MenuRoom(h.Bottom() + look.Pad)
}

// escButton is the Mac's small back button under a title, where Tick put it
// (settleHead), with its key, esc, in its corner, as the other buttons show
// theirs: not everyone knows Escape goes back. A press on it is taken as
// Escape (backPressed). A screen without one has it empty, and so has the
// phone, whose back button is in the header.
func (g *core) escButton() control.Button {
	return control.Button{Rect: g.esc, Label: "‹", Key: "esc"}
}

// drawEsc draws the Mac's small back button.
func (g *core) drawEsc() {
	control.Draw(g, g.escButton(), look.ButtonFill, look.Ink, true)
}
