//go:build !touch

package game

import "gehoer/internal/look"

// titleOver is how far the lesson's title goes past the room it has, in
// pixels: up to the status at the right.
func titleOver(g *Game, title string) float32 {
	x, _, size := g.titlePlace(title)
	return x + g.WidthIn(g.TitleFont, title, size) -
		(g.status.Left - look.Pad)
}
