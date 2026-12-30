package game

import (
	"slices"
	"strings"

	"gehoer/internal/commons"
	"gehoer/internal/effects"
	"gehoer/internal/layout"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// On the Mac the words that flash have a strip of their own, over the staff
// and all that can come on it, on every screen with a staff. They stand on
// one line there, layout.PraiseLine, from one left edge, and never move aside
// (the user, 2026-12-30: "I also don't want the praise text overlapping with
// it"). A long line is written smaller. On a phone they find a place by the
// staff (flashplace.go).

// flashInStrip shows p with text in the strip.
func (g *Game) flashInStrip(p effects.Popup, text string) {
	g.flashing = flashing{canvas: g.Canvas(),
		usual: func(size, _ float32) (effects.Popup, rl.Vector2) {
			return g.stripPopup(p, text, size)
		},
		size: min(p.Size, layout.PraiseMost)}
	q, mid := g.flashing.usual(g.flashing.size, 1)
	g.stage.Flash(q, mid, &g.Kit)
}

// stripPopup is p with text in the strip, at size or as much smaller as it
// takes, and its middle.
func (g *Game) stripPopup(p effects.Popup, text string, size float32) (
	effects.Popup, rl.Vector2) {
	f := g.TitleFont
	x, y, w := g.flashSpot()
	line := y + g.CapHeight(f, layout.PraiseMost)
	points := g.pointsRoom()
	for {
		h := g.flashLines(text, size, w)
		size = h.size
		caps := g.CapHeight(f, size)
		p.Text, p.Size, p.Slot = strings.Join(h.lines, "\n"), size, true
		p.X, p.Y = x, line-caps
		p.Pitch = size * look.TextScale() * titlePitch
		tall := caps + float32(len(h.lines)-1)*p.Pitch
		mid := rl.NewVector2(x+h.width(f)/2, p.Y+tall/2)
		const least = 12
		if size <= least || !anyOver(p.Inks(&g.Kit),
			[]rl.Rectangle{points}, 0, 0) {
			return p, mid
		}
		size-- // it ends short of the points, or stands under them
	}
}

// pointsRoom is where points just won may stand, under the score: as many as
// are ever won at once. It is empty where no points are shown.
func (g *Game) pointsRoom() rl.Rectangle {
	if g.Screen != commons.ScreenExercise || g.DigitFont.BaseSize == 0 {
		return rl.Rectangle{}
	}
	const most = "+8888"
	now := look.Seconds()
	place, _, _ := g.scorePlace(now)
	if place.Box.Width == 0 {
		return rl.Rectangle{}
	}
	mid, size := g.pointsPlace(most, now)
	w, h := g.WidthIn(g.DigitFont, most, size), g.CapHeight(g.DigitFont, size)
	top := mid.Y - size*look.TextScale()/2 + g.CapOffsetIn(g.DigitFont, size)
	return rl.NewRectangle(mid.X-w/2, top, w, h)
}

// keepWordsInStrip places the words anew when the window has another shape.
func (g *Game) keepWordsInStrip() {
	if g.flashing.canvas == g.Canvas() {
		return
	}
	g.flashing.canvas = g.Canvas()
	i := slices.IndexFunc(g.stage.Popups,
		func(p effects.Popup) bool { return p.Slot })
	if i < 0 {
		return
	}
	now := g.stage.Popups[i]
	p, mid := g.flashing.usual(g.flashing.size, 1)
	p.Hold, p.Cut = now.Hold, now.Cut
	g.stage.Flash(p, mid, &g.Kit)
}
