package chips

import (
	"strconv"

	"gehoer/internal/effects"
	"gehoer/internal/kit"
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

// note is the note beside the score, always of one size: a combo that grows
// shows in its colour, its flags and its box. When a wrong answer breaks
// the combo it flashes red.
func (v View) note(now float64) material.SugarKey {
	c := v.Combo
	switch {
	case v.Broke > 0 && now-v.Broke < 0.5:
		return material.SugarKey{Colour: look.Wrong, Filled: true,
			Note: true, Flags: flags(c), Metal: c > 1}
	case c > 1:
		return boxNote(c)
	}
	return material.SugarKey{Colour: ComboColour(c), Filled: true,
		Note: true}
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

// The score stands still while it counts. Its room has cells for more digits
// than it has (kit.WriteCells): the note keeps to the left end, the number to
// the right, and a digit more comes in the room between. As wide as the number
// itself, the box moved with each digit, and what is beside it.

// scoreCells is how many digits the score always has room for.
const scoreCells = 6

// scoreGap is the least room between the note's ink and the number's.
const scoreGap = 9

// digitRoom is how wide a number is with so many cells, its digits at size.
func (v View) digitRoom(cells int, size float32) float32 {
	return float32(cells) * kit.CellWidth(v.DigitFont,
		size*look.TextScale())
}

// digitsIn writes n in cells that end at right, its middle at cy.
func (v View) digitsIn(n int, right, cy, size float32) {
	high := size * look.TextScale()
	kit.WriteCells(v.DigitFont, strconv.Itoa(n), right, cy-high/2, high,
		look.Ink)
}

// scoreRoom is how wide the score is, its note of radius r and its digits at
// size, with no air at its ends.
func (v View) scoreRoom(r, size float32) float32 {
	note := widestNote()
	return (note.right-note.left)*r + scoreGap*look.TextScale() +
		v.digitRoom(max(scoreCells, kit.Cells(v.Score)), size)
}

// ScorePlace is where the score stands: its box, the middle of its note, and
// where the cells of its number end, their top, and the size of the digits.
type ScorePlace struct {
	Box        rl.Rectangle
	Note       rl.Vector2
	Right, Top float32
	Size       float32
}

// placeScore sets the note, of radius r, and the number, at size, in the
// middle of box.
func (v View) placeScore(box rl.Rectangle, r, size float32,
	now float64) ScorePlace {
	air := (box.Width - v.scoreRoom(r, size)) / 2
	cy := box.Y + box.Height/2
	return ScorePlace{Box: box, Size: size,
		Note: rl.NewVector2(box.X+air-widestNote().left*r,
			noteMid(cy, r, v.note(now).Flags)),
		Right: box.X + box.Width - air, Top: v.DigitsTop(cy, size)}
}

// drawScore draws the note, of radius r, and the number in their places.
func (v View) drawScore(p ScorePlace, r float32, now float64) {
	material.DrawSugar(p.Note.X, p.Note.Y, r, v.note(now), rl.White)

	// The number never grows nor changes colour (taken out 2026-12-11),
	// and no bar under it tells the way to the record.
	font, ink := v.DigitFont, scoreInk(v.Combo)
	if struck(v.Combo) && font.Texture.ID != 0 {
		font, ink = effects.StruckFont(font, face(v.Combo)), rl.White
	}
	kit.WriteCells(font, strconv.Itoa(v.Shown), p.Right, p.Top,
		p.Size*look.TextScale(), ink)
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

// widestNote is where the ink of the widest note ends on each side, so the
// note stands on one spot whatever its flags.
func widestNote() inkEdges {
	w := noteInk(0)
	for n := 1; n <= 4; n++ {
		ink := noteInk(n)
		w.left, w.right = min(w.left, ink.left), max(w.right, ink.right)
	}
	return w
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
	return !material.MakeSugar(boxNote(c))
}
