//go:build android || touch

package chips

import (
	"strconv"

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
// questions left of a session, the tally of free practice. Upright that one
// stands at the left, beside the back button, clear of the camera hole.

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
	count := strconv.Itoa(v.Stars)
	w := v.WidthIn(v.DigitFont, count, chipDigits) + 2*r + 12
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
	v.Digits(count, x+2*r+12, cy-chipDigits*look.TextScale()/2,
		chipDigits, look.Ink)
}

// ScoreRect is the score's chip, left of the stars, and the size of its
// digits. It is as wide as what is in it: the note and the score. It stays
// between the camera hole and the stars; a score too wide for that room is
// set smaller.
func (v View) ScoreRect(hd layout.Header) (rl.Rectangle, float32) {
	stars := v.StarRect(hd.Stars)
	score := strconv.Itoa(max(v.Score, 0))
	width := func(size float32) float32 {
		return scoreGlyph() + 12 + v.WidthIn(v.DigitFont, score, size) +
			2*chipAir
	}
	right := stars.X - look.Pad
	room := right
	if h := v.Hole; h.Width > 0 && h.Y < stars.Y+stars.Height &&
		h.X+h.Width < right {
		room = right - (h.X + h.Width) // keep out of the camera hole
	}
	size := float32(chipDigits)
	for size > 16 && width(size) > room {
		size--
	}
	w := width(size)
	return rl.NewRectangle(right-w, stars.Y, w, stars.Height), size
}

// scoreGlyph is the width of the score's note.
func scoreGlyph() float32 { return 26 * look.TextScale() }

// DrawScore draws the score, and in its note the combo. The box stands
// still; only the note beats, at ×1.
func (v View) DrawScore(hd layout.Header, now float64) {
	r, size := v.ScoreRect(hd)
	v.warm(r, round)
	v.drawBox(r, round, true)
	v.drawScore(r, scoreGlyph()/2, strconv.Itoa(v.Shown), size, now)
}

// besideScore is the place of a chip w wide next to the score: left of it,
// or upright beside the back button, the common gap between.
func (v View) besideScore(hd layout.Header, w float32) rl.Rectangle {
	score, _ := v.ScoreRect(hd)
	r := rl.NewRectangle(score.X-look.Pad-w, score.Y, w, score.Height)
	if look.Portrait() {
		r.X = hd.Back.Rect.X + hd.Back.Rect.Width + look.Pad
	}
	return r
}

// HeartsRect is the chip of the lives.
func (v View) HeartsRect(hd layout.Header) rl.Rectangle {
	return v.besideScore(hd, heartsWidth(heart)+2*chipAir)
}

// DrawHearts draws the lives on their chip.
func (v View) DrawHearts(hd layout.Header, now float64) {
	r := v.HeartsRect(hd)
	material.DrawPuffy(r, round, look.KeyFill, false)
	v.drawHearts(r.X+chipAir, r.Y+r.Height/2, heart, now)
}

// ProgressRect is the chip of the questions left: as wide as two digits
// need, so it stands still while they are counted down.
func (v View) ProgressRect(hd layout.Header) rl.Rectangle {
	return v.besideScore(hd, v.WidthIn(v.DigitFont, "20", chipDigits)+
		2*chipAir+40)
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
	left := strconv.Itoa(v.Questions - v.Answered)
	// glyph and number, centred
	w := cw + 5*ts + 12 + v.WidthIn(v.DigitFont, left, chipDigits)
	gx, gy := r.X+(r.Width-w)/2, r.Y+(r.Height-ch)/2
	menus.DrawCardStack(gx, gy, cw, ch, ts)
	v.Digits(left, gx+cw+5*ts+12, r.Y+(r.Height-chipDigits*ts)/2,
		chipDigits, look.Ink)
	look.DrawBand(r, round, chipBand,
		float32(v.Answered)/float32(v.Questions), look.Blue)
}

// TallyRect is the chip of the tally, where a session's progress stands.
func (v View) TallyRect(hd layout.Header) rl.Rectangle {
	r := v.ProgressRect(hd)
	w := v.tallyWidth(10*look.TextScale(), chipDigits) + 2*chipAir
	if !look.Portrait() {
		r.X += r.Width - w // it grows to the left, away from the score
	}
	r.Width = w
	return r
}

// DrawTally draws the tally on its chip.
func (v View) DrawTally(hd layout.Header) {
	r := v.TallyRect(hd)
	material.DrawPuffy(r, round, look.KeyFill, false)
	v.drawTally(r.X+chipAir, r.Y+r.Height/2, 10*look.TextScale(),
		chipDigits)
}
