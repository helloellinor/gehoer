package notation

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Engraver turns musical objects into draw commands.
type Engraver struct {
	MusicFont *MusicFont
}

func NewEngraver(musicFont *MusicFont) *Engraver {
	return &Engraver{MusicFont: musicFont}
}

func ss(staffSpaces float64) float32 {
	return StaffSpacesToPixels(float32(staffSpaces))
}

// PosY returns the pixel y of a staff position.
func PosY(y float32, pos int) float32 {
	return y - ss(float64(pos)*0.5)
}

// GlyphWidth returns the width of a glyph in pixels (0 if unknown).
func (e *Engraver) GlyphWidth(name string) float32 {
	g, ok := e.MusicFont.GetGlyph(name)
	if !ok {
		return 0
	}
	return ss(g.BBox.Width())
}

// Glyph draws a glyph with its SMuFL origin at (x, baselineY).
func (e *Engraver) Glyph(buf *CommandBuffer, name string,
	x, baselineY float32, color rl.Color) {
	g, ok := e.MusicFont.GetGlyph(name)
	if !ok {
		return
	}
	// raylib positions text by the top of the line box; the baseline of
	// this font sits exactly in the middle of it (see
	// raylibFontScaleFactor).
	pos := rl.Vector2{X: x, Y: baselineY - fontRenderSizePx/2}
	buf.AddCommand(NewGlyphCommand(e.MusicFont.Font,
		g.Codepoint, pos, fontRenderSizePx,
		color))
}

// StaffLines draws the five staff lines, each in the colour its line
// index maps to: line 0 is the bottom line, line 4 the top. Use it to
// give some lines a mood of their own.
func (e *Engraver) StaffLines(buf *CommandBuffer,
	x, y, width float32, colour func(line int) rl.Color) {
	thickness := ss(e.MusicFont.EngravingDefaults.StaffLineThickness)
	for line := 0; line < 5; line++ {
		ly := PosY(y, line*2)
		buf.AddCommand(NewLineCommand(
			rl.Vector2{X: x, Y: ly},
			rl.Vector2{X: x + width, Y: ly},
			thickness, colour(line)))
	}
}

// Barline draws a thin barline across the staff at x.
func (e *Engraver) Barline(buf *CommandBuffer, x, y float32,
	color rl.Color) {
	thickness := ss(e.MusicFont.EngravingDefaults.ThinBarlineThickness)
	half := ss(e.MusicFont.EngravingDefaults.StaffLineThickness) / 2
	buf.AddCommand(NewLineCommand(
		rl.Vector2{X: x, Y: PosY(y, 8) - half},
		rl.Vector2{X: x, Y: y + half},
		thickness, color))
}

// Clef draws a clef on the line it belongs to.
func (e *Engraver) Clef(buf *CommandBuffer, name string,
	x, y float32, color rl.Color) {
	e.Glyph(buf, name, x, PosY(y, clefLine(name)), color)
}

// clefLine is the staff position of the line a clef belongs to.
func clefLine(name string) int {
	switch name {
	case "gClef":
		return 2
	case "fClef":
		return 6
	}
	return 4 // cClef: middle line
}

// Ledgers draws a note's ledger lines alone. With several notes, draw
// all their ledger lines first and the heads after (Head), so no line
// crosses another note's head.
func (e *Engraver) Ledgers(buf *CommandBuffer, notehead string,
	x, y float32, pos int, through bool, color rl.Color) {
	g, ok := e.MusicFont.GetGlyph(notehead)
	if !ok {
		return
	}
	defaults := e.MusicFont.EngravingDefaults
	width := ss(g.BBox.Width())
	ext := ss(defaults.LegerLineExtension)
	thick := ss(defaults.LegerLineThickness)
	line := func(x0, x1, ly float32) {
		buf.AddCommand(NewLineCommand(
			rl.Vector2{X: x0, Y: ly},
			rl.Vector2{X: x1, Y: ly},
			thick, color))
	}
	// through: only the line through the head; else all but that one.
	// The line through a head is drawn last, in the head's own colour,
	// so no other note's line shows in its hole (Sak 179).
	ledger := func(p int) {
		if (p == pos) == through {
			line(x-ext, x+width+ext, PosY(y, p))
		}
	}
	for p := -2; p >= pos; p -= 2 {
		ledger(p)
	}
	for p := 10; p <= pos; p += 2 {
		ledger(p)
	}
}

// Head draws a note without its ledger lines: the head at staff
// position pos with its left edge at x, an accidental ("sharp", "flat",
// "natural", "doublesharp", "doubleflat", or "" for none), and a stem
// unless it is a whole note. accidentalShift moves the accidental
// further left (in pixels), for when another notehead is in the way.
func (e *Engraver) Head(buf *CommandBuffer, notehead string,
	x, y float32, pos int, accidental string, accidentalShift float32,
	color rl.Color) {
	g, ok := e.MusicFont.GetGlyph(notehead)
	if !ok {
		return
	}
	defaults := e.MusicFont.EngravingDefaults
	noteY := PosY(y, pos)

	e.Glyph(buf, notehead, x, noteY, color)

	if name := accidentalGlyph(accidental); name != "" {
		accX := x - e.GlyphWidth(name) - ss(0.3) - accidentalShift
		e.Glyph(buf, name, accX, noteY, color)
	}

	if notehead != "noteheadWhole" {
		stemThickness := ss(defaults.StemThickness)
		length := ss(3.5)
		var sx, sy, ey float32
		if pos < 4 { // below the middle line: stem up, on the right
			a := g.Anchors["stemUpSE"]
			sx = x + ss(a[0]) - stemThickness/2
			sy = noteY - ss(a[1])
			ey = noteY - length
		} else {
			a := g.Anchors["stemDownNW"]
			sx = x + ss(a[0]) + stemThickness/2
			sy = noteY - ss(a[1])
			ey = noteY + length
		}
		buf.AddCommand(NewLineCommand(
			rl.Vector2{X: sx, Y: sy},
			rl.Vector2{X: sx, Y: ey},
			stemThickness, color))
	}
}

func accidentalGlyph(acc string) string {
	switch acc {
	case "sharp":
		return "accidentalSharp"
	case "flat":
		return "accidentalFlat"
	case "natural":
		return "accidentalNatural"
	case "doublesharp":
		return "accidentalDoubleSharp"
	case "doubleflat":
		return "accidentalDoubleFlat"
	}
	return ""
}
