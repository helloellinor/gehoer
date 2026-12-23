//go:build android || touch

package game

import (
	"fmt"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The score chip in the phone's header (scorechip.go has what the Mac
// shares with it).

// scoreChipRect is the score box in the phone's header, left of the stars.
func (g *Game) scoreChipRect(stars rl.Rectangle) rl.Rectangle {
	r, _ := g.scoreChip(stars)
	return r
}

// scoreChip is the score box and the size of its digits. It is as wide as
// what is in it: the note (whose flags are the combo) and the score. It
// stays between the camera hole and the stars; a score too wide for that
// room is set smaller.
func (g *Game) scoreChip(stars rl.Rectangle) (rl.Rectangle, float32) {
	shown := fmt.Sprint(max(g.juice.Score, 0))
	width := func(size float32) float32 {
		digits := g.WidthIn(g.DigitFont, shown, size)
		return scoreGlyph() + 12 + digits + 2*18
	}
	right := stars.X - look.Pad
	room := right
	c := g.Canvas().Hole
	if c.Width > 0 && c.Y < stars.Y+stars.Height && c.X+c.Width < right {
		room = right - (c.X + c.Width) // keep out of the camera hole
	}
	size := float32(30)
	for size > 16 && width(size) > room {
		size--
	}
	w := width(size)
	return rl.NewRectangle(right-w, stars.Y, w, stars.Height), size
}

// scoreGlyph is the width of the score's note glyph.
func scoreGlyph() float32 { return 26 * look.TextScale() }

// drawScoreChip shows the score, and in its note the combo.
func (g *Game) drawScoreChip(stars rl.Rectangle, now float64) {
	r, size := g.scoreChip(stars)
	shown := fmt.Sprint(g.shownScore())
	// the number never grows nor changes colour (taken out 2026-12-11)
	const f = float32(1)
	round := look.Corners{look.Small, look.Small, look.Small, look.Small}
	note, beat := g.scoreNote(now)
	// the box stands still; only the note beats, at ×1
	fill := g.drawComboBox(r, r, round, &note, true)
	if _, metal := g.comboFace(); metal {
		beat = 1 // struck in metal: it is part of it, still
	}
	cy := r.Y + r.Height/2
	gr := scoreGlyph() / 2
	noteX, x := g.scoreLayout(r, gr, shown, size*f, note.Flags)
	material.DrawSugar(noteX, noteMid(cy, gr, note.Flags), gr*beat, note,
		rl.White)
	// no bar under it for the way to the record (dropped 2026-12-11)
	g.scoreDigits(shown, x, g.DigitsTop(cy, size*f), size*f,
		scoreInk(g.comboTier()), fill != look.KeyFill)
}
