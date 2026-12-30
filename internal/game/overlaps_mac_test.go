//go:build !touch

package game

import (
	"strconv"

	"gehoer/internal/look"
	"gehoer/internal/menus"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// scoreParts are the places of the score and what stands beside it.
func (g *Game) scoreParts() frameParts {
	f := frameParts{"the title": {g.headX, g.headY, 0, g.head.size}}
	x := g.status.Left
	for i, p := range g.status.Parts() {
		f["counter "+strconv.Itoa(i+1)] = [4]float32{x, p.Width}
		x += p.Width + menus.MacGap
	}
	v, now := g.chips(), look.Seconds()
	g.scoreShown(f, v.PlaceScore(&g.status, g.macStatusMid(), now),
		func() { v.DrawRow(&g.status, g.macStatusMid(), now) })
	return f
}

// addCounters adds what counts at the top of the question's screen, and the
// back button under its title.
func (g *Game) addCounters(add func(string, rl.Rectangle, bool)) {
	add("the back button", g.Esc, true)
	x, cy := g.status.Left, g.macStatusMid()
	for i, p := range g.status.Parts() {
		add("counter "+strconv.Itoa(i+1), rl.NewRectangle(x, cy-25,
			p.Width, 50), true)
		x += p.Width + menus.MacGap
	}
}
