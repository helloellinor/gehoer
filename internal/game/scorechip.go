package game

import (
	"fmt"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The score chip: the score, rolling up, and the note beside it whose
// flags and metal show the combo.

// rollScore moves the drawn score towards the real one.
func (g *Game) rollScore() int {
	j := &g.juice
	// the more luck, the quicker it rolls
	speed := 9 + 4*float32(j.chipLevel)
	gap := float32(j.score) - j.shown
	j.shown += gap * min(1, look.FrameSeconds()*speed)
	if math.Abs(float64(float32(j.score)-j.shown)) < 0.5 {
		j.shown = float32(j.score)
	}
	return int(j.shown + 0.5)
}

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
	shown := fmt.Sprint(max(g.juice.score, 0))
	width := func(size float32) float32 {
		digits := g.WidthIn(g.DigitFont, shown, size)
		return scoreGlyph() + 12 + digits + 2*18
	}
	right := stars.X - look.Pad
	room := right
	if c, ok := cutout(); ok && c.Y < stars.Y+stars.Height && c.X+c.Width < right {
		room = right - (c.X + c.Width) // keep out of the camera hole
	}
	size := float32(30)
	for size > 16 && width(size) > room {
		size--
	}
	w := width(size)
	return rl.NewRectangle(right-w, stars.Y, w, stars.Height), size
}

// scoreNote is the note in the score chip, which shows the combo: a
// crotchet at ×1, and a flag more for each step, in gold, up to four at
// ×5; faster notes for a faster run. As the combo grows it beats (f is
// how much bigger it is drawn); when a wrong answer breaks it, it flashes
// red as a crotchet again.
func (g *Game) scoreNote(now float64) (key material.SugarKey, f float32) {
	j := &g.juice
	c := g.comboTier()
	switch {
	case c > j.comboSeen:
		j.comboAt = now
	case c < j.comboSeen:
		j.comboLostAt = now
	}
	j.comboSeen = c
	key = material.SugarKey{Colour: comboColour(c, now), Filled: true, Note: true}
	key.Flags = min(c-1, 4)
	key.Metal = c > 1 // bronze, silver, gold, diamond: polished
	if gone := now - j.comboLostAt; j.comboLostAt > 0 && gone < 0.5 {
		key.Colour = look.Wrong // broken
	}
	return key, swell(now-j.comboAt, 0.35)
}

// comboTier is the step the score box shows: the combo, 1 to 5 (a
// rainbow above diamond was tried and dropped, 2026-12-11).
func (g *Game) comboTier() int { return g.combo() }

// comboColour is the colour of the score's note at tier c: ink, then
// bronze, silver and gold, diamond's ice at ×5, and the rainbow, its hue
// running round.
func comboColour(c int, now float64) rl.Color {
	if c == 1 {
		return look.Ink
	}
	if m := comboMetal(c); m != nil {
		return m[2] // the metal's middle tone
	}
	if c == 5 {
		return rl.NewColor(190, 225, 245, 255) // ice
	}
	// the last: the rainbow, its hue running round
	hue := float32(math.Mod(now*90, 360))
	return rl.ColorFromHSV(hue, 0.6, 0.95)
}

// drawComboBox draws the score's box at base, grown to box: it takes the
// colour of the combo, bevelled metal (Fasa): bronze, silver, gold,
// diamond; and the note in it the same metal. At ×1 it is a plain box,
// or none when plain is false (the Mac's row has no boxes). It returns
// the box's colour, colKey for plain or none.
func (g *Game) drawComboBox(base, box rl.Rectangle, round look.Corners,
	note *material.SugarKey, now float64, plain bool) rl.Color {
	c := g.comboTier()
	g.warmCombo(base, round)
	if c <= 1 {
		if plain {
			material.DrawPuffy(box, round, look.KeyFill, false)
		}
		return look.KeyFill
	}
	fill := comboColour(c, now)
	if note.Colour != look.Wrong {
		// the note in the box's own metal, a deeper band of it, so it
		// looks of a piece with the box and still stands out
		note.Colour, note.Metal = material.Hex(0x2f6aa8), false // diamond's deep ice
		if kind, ok := g.comboFace(); ok {
			// struck into the box, as the number is (satin.go)
			*note = material.SugarKey{Filled: true, Note: true,
				Flags: note.Flags, Emboss: true,
				Satin: material.FaceMetals[kind]}
		}
	}
	kind := material.FaceDiamond
	if c <= 4 {
		// metal stands by itself: a cushion under it, with its lip
		// and glow, was lit otherwise than the metal
		kind = material.FaceKind(c - 2)
	} else {
		material.DrawPuffy(box, round, fill, false) // raised, as on the sheet
	}
	material.DrawFace(base, box, round, kind)
	return fill
}

// warmWait counts the frames since warmCombo last made something.
var warmWait int

// warmCombo makes what the steps of the combo above this one will
// show: the box's face, its struck digits and its note. Made in the
// frame the combo came, they stopped the game for a moment (Sak 135).
// One thing a frame, the nearest step first, and in a frame without
// sound if one comes soon.
func (g *Game) warmCombo(base rl.Rectangle, round look.Corners) {
	warmWait++
	if look.Busy != nil && look.Busy() && warmWait < 30 {
		return
	}
	for c := g.comboTier() + 1; c <= 5; c++ {
		if g.warmStep(c, base, round) {
			warmWait = 0
			return
		}
	}
}

// warmStep makes one thing step c of the combo lacks, and tells
// whether it made any.
func (g *core) warmStep(c int, base rl.Rectangle, round look.Corners) bool {
	flags := min(c-1, 4)
	if c == 5 {
		if _, made := material.FaceFor(base, round, material.FaceDiamond); made {
			return true
		}
		note := material.SugarKey{Colour: material.Hex(0x2f6aa8), Filled: true, Note: true,
			Flags: flags}
		_, had := material.SugarCache[note]
		material.SugarTexture(note)
		return !had
	}
	kind := material.FaceKind(c - 2)
	if _, made := material.FaceFor(base, round, kind); made {
		return true
	}
	if _, ok := embossFonts[kind]; !ok && g.DigitFont.Texture.ID != 0 {
		g.embossFont(kind)
		return true
	}
	note := material.SugarKey{Filled: true, Note: true, Flags: flags,
		Emboss: true, Satin: material.FaceMetals[kind]}
	_, had := material.SugarCache[note]
	material.SugarTexture(note)
	return !had
}

// comboMetal is the metal of combo c: bronze, silver, gold; nil for none
// (×1) and for the rainbow (×5).
func comboMetal(c int) material.MetalColours {
	switch c {
	case 2:
		return material.MetalBronze
	case 3:
		return material.MetalSilver
	case 4:
		return material.MetalGold
	}
	return nil
}

// scoreGlyph is the width of the score's note glyph.
func scoreGlyph() float32 { return 26 * look.TextScale() }

// drawScoreChip shows the score, and in its note the combo.
func (g *Game) drawScoreChip(stars rl.Rectangle, now float64) {
	r, size := g.scoreChip(stars)
	shown := fmt.Sprint(g.rollScore())
	// the number never grows nor changes colour (taken out 2026-12-11)
	const f = float32(1)
	round := look.Corners{look.Small, look.Small, look.Small, look.Small}
	note, beat := g.scoreNote(now)
	// the box stands still; only the note beats, at ×1
	fill := g.drawComboBox(r, r, round, &note, now, true)
	if _, metal := g.comboFace(); metal {
		beat = 1 // struck in metal: it is part of it, still
	}
	cy := r.Y + r.Height/2
	gr := scoreGlyph() / 2
	noteX, x := g.scoreLayout(r, gr, shown, size*f, note.Flags)
	material.DrawSugar(noteX, noteMid(cy, gr, note.Flags), gr*beat, note,
		rl.White)
	ink := look.Ink
	// no bar under it for the way to the record (dropped 2026-12-11)
	g.scoreDigits(shown, x, g.digitsTop(cy, size*f), size*f, ink,
		fill != look.KeyFill)
}

// scoreGap is the room between the note's ink and the number's.
const scoreGap = 9

// scoreLayout sets the note (radius gr) and the number s (at size) in
// box, measured by their ink and not by their boxes: as far from the
// box's left edge to the note as from the number to its right edge. It
// gives the note's centre and where the number is drawn from.
func (g *Game) scoreLayout(box rl.Rectangle, gr float32, s string,
	size float32, flags int) (noteX, digitsX float32) {
	nl, nr := noteInk(flags)
	dl, dr := g.digitInk(s, size)
	noteW := (nr - nl) * gr
	gap := scoreGap * look.TextScale()
	x := box.X + (box.Width-noteW-gap-(dr-dl))/2
	return x - nl*gr, x + noteW + gap - dl
}

// digitInk is where the ink of the number s at size begins and ends,
// from where it is drawn: its first glyph's left edge and its last
// glyph's right edge, without the empty room the font keeps round them.
func (g *core) digitInk(s string, size float32) (left, right float32) {
	f := g.DigitFont
	rs := []rune(s)
	if len(rs) == 0 || f.BaseSize == 0 {
		return 0, g.WidthIn(f, s, size)
	}
	k := size * look.TextScale() / float32(f.BaseSize)
	first := rl.GetGlyphInfo(f, rs[0])
	last := rl.GetGlyphInfo(f, rs[len(rs)-1])
	end := float32(last.OffsetX + last.Image.Width)
	slack := (float32(last.AdvanceX) - end) * k
	return float32(first.OffsetX) * k, g.WidthIn(f, s, size) - slack
}

var noteInks = map[int][2]float32{}

// noteInk is where the ink of a note with flags begins and ends, left
// and right of its centre, in parts of its radius.
func noteInk(flags int) (left, right float32) {
	if v, ok := noteInks[flags]; ok {
		return v[0], v[1]
	}
	const s = 200.0
	key := material.SugarKey{Filled: true, Note: true, Flags: flags}
	lo, hi := s, 0.0
	for y := 0.5; y < s; y++ {
		for x := 0.5; x < s; x++ {
			if material.InShape(key, x, y, s, 1) {
				lo, hi = min(lo, x), max(hi, x)
			}
		}
	}
	r := s / 2 * 0.86 // the radius inShape draws within
	v := [2]float32{float32((lo - s/2) / r), float32((hi - s/2) / r)}
	noteInks[flags] = v
	return v[0], v[1]
}

var noteInksV = map[int][2]float32{}

// noteInkV is the same up and down: where the note's ink begins above
// its centre and ends below it, in parts of its radius.
func noteInkV(flags int) (top, bottom float32) {
	if v, ok := noteInksV[flags]; ok {
		return v[0], v[1]
	}
	const s = 200.0
	key := material.SugarKey{Filled: true, Note: true, Flags: flags}
	lo, hi := s, 0.0
	for y := 0.5; y < s; y++ {
		for x := 0.5; x < s; x++ {
			if material.InShape(key, x, y, s, 1) {
				lo, hi = min(lo, y), max(hi, y)
			}
		}
	}
	r := s / 2 * 0.86
	v := [2]float32{float32((lo - s/2) / r), float32((hi - s/2) / r)}
	noteInksV[flags] = v
	return v[0], v[1]
}

// noteMid is the centre to draw a note of radius gr at, so that its ink
// stands as far above cy as below it.
func noteMid(cy, gr float32, flags int) float32 {
	top, bottom := noteInkV(flags)
	return cy - (top+bottom)/2*gr
}
