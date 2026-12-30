//go:build touch

package game

import "gehoer/internal/look"

// titleOver is how far the lesson's title goes past the room it has, in
// pixels: up to the screen's edge, or lying down to the chips.
func titleOver(g *Game, title string) float32 {
	hd := g.headerNow(false)
	p := g.titlePlace(title, hd)
	room := look.ScreenWidth - look.Pad
	if !hd.TwoRows {
		room = g.chipsLeft(hd) - look.Pad
	}
	return p.x + p.width(g.TitleFont) - room
}
