package chips

import (
	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The score: the number, and the note beside it whose flags and metal show
// the combo. At ×1 both are ink; at ×2, ×3 and ×4 they are struck into a
// box of bronze, silver and gold; at ×5 they stand on diamond.

// face is what the score's box is made of at combo c, 2 to 5.
func face(c int) material.FaceKind { return material.FaceKind(c - 2) }

// struck reports whether the score is struck into metal at combo c.
func struck(c int) bool { return c >= 2 && c <= 4 }

// ComboColour is the colour of the score's note at combo c: ink, then
// bronze, silver and gold, and diamond's ice at ×5.
func ComboColour(c int) rl.Color {
	// the middle tone of each metal
	switch c {
	case 1:
		return look.Ink
	case 2:
		return material.MetalBronze[2]
	case 3:
		return material.MetalSilver[2]
	case 4:
		return material.MetalGold[2]
	}
	return rl.NewColor(190, 225, 245, 255) // ice
}

// scoreInk is the ink of the score at combo c, where it is not struck into
// metal: the theme's own, but black on diamond, which is as pale a ground
// in the dark as in the light.
func scoreInk(c int) rl.Color {
	if c == 5 {
		return look.OnStar
	}
	return look.Ink
}

// flags is how many flags the note has at combo c: none on the crotchet at
// ×1, and one more for each step; faster notes for a faster run.
func flags(c int) int { return min(c-1, 4) }

// boxNote is the note as it stands in the box of combo c, 2 to 5: struck
// into the metal, as the number is, or on diamond a deeper ice, so it looks
// of a piece with the box and still stands out.
func boxNote(c int) material.SugarKey {
	key := material.SugarKey{Filled: true, Note: true, Flags: flags(c)}
	if struck(c) {
		key.Emboss = true
		key.Satin = material.FaceMetals[face(c)]
	} else {
		key.Colour = material.Hex(0x2f6aa8)
	}
	return key
}

// note is the note beside the score, and how much larger it is drawn now:
// it beats as the combo grows, but not when it is part of the metal. When
// a wrong answer breaks the combo it flashes red.
func (v View) note(now float64) (key material.SugarKey, beat float32) {
	c := v.Combo
	beat = 1
	if !struck(c) {
		beat = effects.Swell(now-v.Grew, 0.35)
	}
	switch {
	case v.Broke > 0 && now-v.Broke < 0.5:
		return material.SugarKey{Colour: look.Wrong, Filled: true,
			Note: true, Flags: flags(c), Metal: c > 1}, beat
	case c > 1:
		return boxNote(c), beat
	}
	return material.SugarKey{Colour: ComboColour(c), Filled: true,
		Note: true}, beat
}

// drawBox draws the score's box: bevelled metal or diamond (Fasa) from ×2.
// At ×1 it is a plain box, or none when plain is false (the Mac's row has
// no boxes).
func (v View) drawBox(box rl.Rectangle, round look.Corners, plain bool) {
	c := v.Combo
	switch {
	case c <= 1 && plain:
		material.DrawPuffy(box, round, look.KeyFill, false)
	case c == 5:
		// raised, as on the sheet. Metal stands by itself: a cushion
		// under it, with its lip and glow, was lit otherwise
		material.DrawPuffy(box, round, ComboColour(c), false)
	}
	if c > 1 {
		material.DrawFace(box, box, round, face(c))
	}
}

// drawScore draws the note, of radius r, and the number shown, at size, in
// box: set by their ink, their middle at the box's.
func (v View) drawScore(box rl.Rectangle, r float32, shown string,
	size float32, now float64) {
	key, beat := v.note(now)
	cy := box.Y + box.Height/2
	noteX, x := v.layScore(box, r, shown, size, key.Flags)
	material.DrawSugar(noteX, noteMid(cy, r, key.Flags), r*beat, key,
		rl.White)

	// The number never grows nor changes colour (taken out 2026-12-11),
	// and no bar under it tells the way to the record.
	y := v.DigitsTop(cy, size)
	if struck(v.Combo) && v.DigitFont.Texture.ID != 0 {
		v.TextIn(effects.StruckFont(v.DigitFont, face(v.Combo)), shown,
			x, y, size, rl.White)
		return
	}
	v.Digits(shown, x, y, size, scoreInk(v.Combo))
}

// scoreGap is the room between the note's ink and the number's.
const scoreGap = 9

// layScore sets the note, of radius r, and the number s, at size, in box,
// measured by their ink and not by their boxes: as far from the box's left
// edge to the note as from the number to its right edge. It gives the
// note's centre and where the number is drawn from.
func (v View) layScore(box rl.Rectangle, r float32, s string, size float32,
	flags int) (noteX, digitsX float32) {
	note := noteInk(flags)
	left, right := v.digitInk(s, size)
	noteW := (note.right - note.left) * r
	gap := scoreGap * look.TextScale()
	x := box.X + (box.Width-noteW-gap-(right-left))/2
	return x - note.left*r, x + noteW + gap - left
}

// digitInk is where the ink of the number s at size begins and ends, from
// where it is drawn: its first glyph's left edge and its last glyph's right
// edge, without the empty room the font keeps round them.
func (v View) digitInk(s string, size float32) (left, right float32) {
	f := v.DigitFont
	if s == "" || f.BaseSize == 0 {
		return 0, v.WidthIn(f, s, size)
	}
	k := size * look.TextScale() / float32(f.BaseSize)
	first := rl.GetGlyphInfo(f, rune(s[0])) // digits: a byte each
	last := rl.GetGlyphInfo(f, rune(s[len(s)-1]))
	end := float32(last.OffsetX + last.Image.Width)
	slack := (float32(last.AdvanceX) - end) * k
	return float32(first.OffsetX) * k, v.WidthIn(f, s, size) - slack
}

// inkEdges is where the ink of a shape ends on each side of its centre, in
// parts of its radius: left and top are below zero.
type inkEdges struct{ left, right, top, bottom float32 }

// noteInks are the notes measured, by their flags.
var noteInks = map[int]inkEdges{}

// noteInk is where the ink of a note with flags ends.
func noteInk(flags int) inkEdges {
	if ink, ok := noteInks[flags]; ok {
		return ink
	}
	const s = 200.0
	key := material.SugarKey{Filled: true, Note: true, Flags: flags}
	left, right, top, bottom := s, 0.0, s, 0.0
	for y := 0.5; y < s; y++ {
		for x := 0.5; x < s; x++ {
			if material.InShape(key, x, y, s, 1) {
				left, right = min(left, x), max(right, x)
				top, bottom = min(top, y), max(bottom, y)
			}
		}
	}
	part := func(at float64) float32 {
		const r = s / 2 * 0.86 // the radius InShape draws within
		return float32((at - s/2) / r)
	}
	ink := inkEdges{part(left), part(right), part(top), part(bottom)}
	noteInks[flags] = ink
	return ink
}

// noteMid is the centre to draw a note of radius r at, so that its ink
// stands as far above cy as below it.
func noteMid(cy, r float32, flags int) float32 {
	ink := noteInk(flags)
	return cy - (ink.top+ink.bottom)/2*r
}

// warmWait counts the frames since warm last made something.
var warmWait int

// warm makes what the steps of the combo above this one will show: the
// box's face, its struck digits and its note. Made in the frame the combo
// came, they stopped the game for a moment (Sak 135). One thing a frame,
// the nearest step first, and in a frame without sound if one comes soon.
func (v View) warm(box rl.Rectangle, round look.Corners) {
	warmWait++
	if look.Busy() && warmWait < 30 {
		return
	}
	for c := v.Combo + 1; c <= 5; c++ {
		if v.warmStep(c, box, round) {
			warmWait = 0
			return
		}
	}
}

// warmStep makes one thing step c of the combo lacks, and tells whether it
// made any.
func (v View) warmStep(c int, box rl.Rectangle, round look.Corners) bool {
	kind := face(c)
	if _, made := material.FaceFor(box, round, kind); made {
		return true
	}
	if struck(c) && !effects.Struck(kind) && v.DigitFont.Texture.ID != 0 {
		effects.StruckFont(v.DigitFont, kind)
		return true
	}
	key := boxNote(c)
	_, had := material.SugarCache[key]
	material.SugarTexture(key)
	return !had
}
