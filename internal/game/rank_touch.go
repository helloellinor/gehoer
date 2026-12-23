//go:build android || touch

package game

import (
	"fmt"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/menus"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The chips in the phone's header for how far a lesson has come and for
// free practice's tally; the Mac has them in its status row
// (statusrow_mac.go).

// progressChipRect is the pill for how much is left of a lesson or a
// gjentaking session, in the row of chips: left of the score, or upright
// left of the camera hole, where there is room.
func (g *Game) progressChipRect(hd layout.Header) rl.Rectangle {
	score := g.scoreChipRect(g.starChipRect(hd.Stars))
	w := g.WidthIn(g.DigitFont, "20", 30) + 2*18 + 40
	r := rl.NewRectangle(score.X-look.Pad-w, score.Y, w, score.Height)
	if look.Portrait() {
		// upright: on the left, beside the back button, the common gap
		// between
		r.X = hd.Back.Rect.X + hd.Back.Rect.Width + look.Pad
	}
	return r
}

// drawProgressChip draws that pill: a little stack of cards, the number of
// questions left, and as its bottom edge how far the session has come.
func (g *Game) drawProgressChip(hd layout.Header) {
	n := g.sessionSize()
	if n == 0 {
		return
	}
	r := g.progressChipRect(hd)
	c := look.Corners{look.Small, look.Small, look.Small, look.Small}
	material.DrawPuffy(r, c, look.KeyFill, false)
	ts := look.TextScale()
	// the glyph: two cards, one behind the other
	cw, ch := 14*ts, 19*ts
	done := g.sessionAnswered()
	left := fmt.Sprint(n - done)
	// glyph and number, centred
	w := cw + 5*ts + 12 + g.WidthIn(g.DigitFont, left, 30)
	gx, gy := r.X+(r.Width-w)/2, r.Y+(r.Height-ch)/2
	menus.DrawCardStack(gx, gy, cw, ch, ts)
	g.Digits(left, gx+cw+5*ts+12, r.Y+(r.Height-30*ts)/2, 30, look.Ink)
	look.DrawBand(r, c, chipBand, float32(done)/float32(n),
		look.Blue)
}

// chipBand is how high the band along the bottom of a chip is, that tells
// how far something has come (the session's questions, the day's goal).
const chipBand = 7

// tallyChipRect is where the tally's chip stands: where a lesson's
// progress chip does.
func (g *Game) tallyChipRect(hd layout.Header) rl.Rectangle {
	r := g.progressChipRect(hd)
	w := g.tallyWidth(10*look.TextScale(), 30) + 2*18
	if !look.Portrait() {
		r.X += r.Width - w // it grows to the left, away from the score
	}
	r.Width = w
	return r
}

func (g *Game) drawTallyChip(hd layout.Header) {
	r := g.tallyChipRect(hd)
	const s = look.Small
	material.DrawPuffy(r, look.Corners{s, s, s, s}, look.KeyFill, false)
	g.drawTally(r.X+18, r.Y+r.Height/2, 10*look.TextScale(), 30)
}
