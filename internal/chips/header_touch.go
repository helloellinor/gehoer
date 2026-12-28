//go:build android || touch

package chips

import (
	"gehoer/internal/control"
	"gehoer/internal/effects"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/menus"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The chips in the phone's header, from the right: the stars, the score,
// and one more that tells how far it has come: the lives in Spel, the
// questions left of a session, the tally of free practice. Where the title
// has a row of its own, as upright, that one stands at the left, beside the
// back button; the tally, which is wider, in the title's row. Where a camera
// hole leaves no room for the score beside the stars, the score and the
// lives, or the questions, change places.

const (
	chipDigits = 30 // the size of every number
	chipAir    = 18 // the air at each end of a chip
	// chipBand is how high the band along the bottom of a chip is, that
	// tells how far a session has come
	chipBand = 7
	heart    = 15 // the radius of a life
)

// round are the corners of a chip.
var round = look.Corners{look.Small, look.Small, look.Small, look.Small}

// DrawStars draws the number of stars on its chip b.
func (v View) DrawStars(b control.Button, now float64) {
	const r = 18
	w := v.digitRoom(v.starCells(), chipDigits) + 2*r + 12
	b.Rect = v.StarRect(b)
	// the chip swells when a won star lands in it
	f := effects.Swell(now-v.Landed, 0.16)
	chip := control.Button{Rect: effects.Grow(b.Rect, f),
		Corners: b.Corners, OnPanel: true}
	control.Draw(v.Kit, chip, look.ButtonFill, look.Ink, false)
	// centred in the part of the box inside its corner curves: a large
	// corner on one side takes room there, so the content moves away
	// from it; how far each curve reaches in at mid-height of the corner
	inL := max(b.Corners[0], b.Corners[3]) * (1 - 0.7071)
	inR := max(b.Corners[1], b.Corners[2]) * (1 - 0.7071)
	x := b.Rect.X + inL + (b.Rect.Width-inL-inR-w)/2
	cy := b.Rect.Y + b.Rect.Height/2
	material.DrawStarOf(x+r, cy, r, v.Stars)
	v.digitsIn(v.Stars, x+w, cy, chipDigits)
}

// ScoreRect is the score's chip, left of the stars: as wide whatever the
// score is.
func (v View) ScoreRect(hd layout.Header) rl.Rectangle {
	inner := v.scoreRoom(scoreGlyph()/2, chipDigits)
	if v.changed(hd) {
		return v.leftChip(hd, inner)
	}
	return v.rightChip(hd, inner)
}

// changed reports whether the score has changed places with the chip beside
// the back button: when it would reach in under the camera hole.
func (v View) changed(hd layout.Header) bool {
	stars, hole := v.StarRect(hd.Stars), v.Hole
	if !hd.TwoRows || hole.Width <= 0 ||
		hole.Y > stars.Y+stars.Height || hole.X > stars.X {
		return false
	}
	w := v.scoreRoom(scoreGlyph()/2, chipDigits) + 2*chipAir
	return stars.X-look.Pad-w < hole.X+hole.Width
}

// chipWidth is how wide a chip is round what is inner wide. Where the room
// up to the camera hole is short, the air at its ends gives way.
func chipWidth(inner, room float32) float32 {
	return min(inner+2*chipAir, max(room, inner+2*chipAir/3))
}

// holeReach is how far a chip may reach into the gap kept round the camera
// hole (Hole, a look.Pad on each side): half of it is left.
const holeReach = look.Pad / 2

// leftChip is a chip beside the back button, round what is inner wide.
func (v View) leftChip(hd layout.Header, inner float32) rl.Rectangle {
	stars, back := v.StarRect(hd.Stars), hd.Back.Rect
	x := back.X + back.Width + look.Pad
	w := inner + 2*chipAir
	if v.changed(hd) {
		w = chipWidth(inner, v.Hole.X+holeReach-x)
	}
	return rl.NewRectangle(x, stars.Y, w, stars.Height)
}

// rightChip is a chip beside the stars, round what is inner wide.
func (v View) rightChip(hd layout.Header, inner float32) rl.Rectangle {
	stars := v.StarRect(hd.Stars)
	right := stars.X - look.Pad
	w := inner + 2*chipAir
	if v.changed(hd) {
		w = chipWidth(inner,
			right-v.Hole.X-v.Hole.Width+holeReach)
	}
	return rl.NewRectangle(right-w, stars.Y, w, stars.Height)
}

// scoreGlyph is the width of the score's note.
func scoreGlyph() float32 { return 26 * look.TextScale() }

// DrawScore draws the score, and in its note the combo. The box stands
// still; only the note beats, at ×1.
func (v View) DrawScore(hd layout.Header, now float64) {
	p := v.PlaceScore(hd, now)
	v.warm(p.Box, round)
	v.drawBox(p.Box, round, true)
	v.drawScore(p, scoreGlyph()/2, now)
}

// PlaceScore is where the score stands on its chip.
func (v View) PlaceScore(hd layout.Header, now float64) ScorePlace {
	return v.placeScore(v.ScoreRect(hd), scoreGlyph()/2, chipDigits,
		now)
}

// besideScore is the chip next to the score, round what is inner wide: left
// of it, or with the title in a row of its own beside the back button.
func (v View) besideScore(hd layout.Header, inner float32) rl.Rectangle {
	switch {
	case v.changed(hd):
		return v.rightChip(hd, inner)
	case hd.TwoRows:
		return v.leftChip(hd, inner)
	}
	score := v.ScoreRect(hd)
	w := inner + 2*chipAir
	return rl.NewRectangle(score.X-look.Pad-w, score.Y, w, score.Height)
}

// HeartsRect is the chip of the lives.
func (v View) HeartsRect(hd layout.Header) rl.Rectangle {
	return v.besideScore(hd, heartsWidth(heart))
}

// DrawHearts draws the lives on their chip.
func (v View) DrawHearts(hd layout.Header, now float64) {
	r := v.HeartsRect(hd)
	material.DrawPuffy(r, round, look.KeyFill, false)
	air := (r.Width - heartsWidth(heart)) / 2
	v.drawHearts(r.X+air, r.Y+r.Height/2, heart, now)
}

// ProgressRect is the chip of the questions left: as wide as two digits
// need, so it stands still while they are counted down.
func (v View) ProgressRect(hd layout.Header) rl.Rectangle {
	return v.besideScore(hd, v.digitRoom(2, chipDigits)+40)
}

// DrawProgress draws the questions left of a session: a little stack of
// cards, as the lesson list counts them, the number, and as the chip's
// bottom edge how far the session has come.
func (v View) DrawProgress(hd layout.Header) {
	if v.Questions == 0 {
		return
	}
	r := v.ProgressRect(hd)
	material.DrawPuffy(r, round, look.KeyFill, false)
	ts := look.TextScale()
	// the glyph: two cards, one behind the other
	cw, ch := 14*ts, 19*ts
	// glyph and number, centred
	w := cw + 5*ts + 12 + v.digitRoom(2, chipDigits)
	gx, gy := r.X+(r.Width-w)/2, r.Y+(r.Height-ch)/2
	menus.DrawCardStack(gx, gy, cw, ch, ts)
	v.digitsIn(v.Questions-v.Answered, gx+w, r.Y+r.Height/2, chipDigits)
	look.DrawBand(r, round, chipBand,
		float32(v.Answered)/float32(v.Questions), look.Blue)
}

// TallyRect is the chip of the tally: where a session's progress stands, or,
// where the title has a row of its own, at the right end of that, beside the
// pencil: it is too wide for the other.
func (v View) TallyRect(hd layout.Header) rl.Rectangle {
	inner := v.tallyWidth(10*look.TextScale(), chipDigits)
	if !hd.TwoRows {
		return v.besideScore(hd, inner)
	}
	r := hd.UnderStars(hd.Stars.Rect.Height)
	w := inner + 2*chipAir
	r.X, r.Width = r.X-look.Pad-w, w
	return r
}

// DrawTally draws the tally on its chip.
func (v View) DrawTally(hd layout.Header) {
	r := v.TallyRect(hd)
	material.DrawPuffy(r, round, look.KeyFill, false)
	v.drawTally(r.X+chipAir, r.Y+r.Height/2, 10*look.TextScale(),
		chipDigits)
}
