// Package engraver turns musical objects into draw commands.
//
// Coordinates: y is always the pixel position of the bottom staff line.
// A staff position counts diatonic steps upwards from that line, so each
// step is half a staff space (0 = bottom line, 1 = first space, 8 = top line).
package engraver

import (
	"gehoer/musicfont"
	"gehoer/renderer"
	"gehoer/units"
)

type Engraver struct {
	MusicFont *musicfont.MusicFont
}

func NewEngraver(musicFont *musicfont.MusicFont) *Engraver {
	return &Engraver{MusicFont: musicFont}
}

func ss(staffSpaces float64) float32 {
	return units.StaffSpacesToPixels(float32(staffSpaces))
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
func (e *Engraver) Glyph(buf *renderer.CommandBuffer, name string, x, baselineY float32, color renderer.Color) {
	g, ok := e.MusicFont.GetGlyph(name)
	if !ok {
		return
	}
	// raylib positions text by the top of the line box; the baseline of this
	// font sits exactly in the middle of it (see settings.RaylibFontScaleFactor).
	pos := renderer.Vector2{X: x, Y: baselineY - units.FontRenderSizePx/2}
	buf.AddCommand(renderer.NewGlyphCommand(e.MusicFont.Font, g.Codepoint, pos, units.FontRenderSizePx, color))
}

// Staff draws the five staff lines from x to x+width.
func (e *Engraver) Staff(buf *renderer.CommandBuffer, x, y, width float32, color renderer.Color) {
	thickness := ss(e.MusicFont.EngravingDefaults.StaffLineThickness)
	for line := 0; line < 5; line++ {
		ly := PosY(y, line*2)
		buf.AddCommand(renderer.NewLineCommand(renderer.Vector2{X: x, Y: ly}, renderer.Vector2{X: x + width, Y: ly}, thickness, color))
	}
}

// Barline draws a thin barline across the staff at x.
func (e *Engraver) Barline(buf *renderer.CommandBuffer, x, y float32, color renderer.Color) {
	thickness := ss(e.MusicFont.EngravingDefaults.ThinBarlineThickness)
	half := ss(e.MusicFont.EngravingDefaults.StaffLineThickness) / 2
	buf.AddCommand(renderer.NewLineCommand(renderer.Vector2{X: x, Y: PosY(y, 8) - half}, renderer.Vector2{X: x, Y: y + half}, thickness, color))
}

// Clef draws a clef on the line it belongs to.
func (e *Engraver) Clef(buf *renderer.CommandBuffer, name string, x, y float32, color renderer.Color) {
	pos := 4 // cClef: middle line
	switch name {
	case "gClef":
		pos = 2
	case "fClef":
		pos = 6
	}
	e.Glyph(buf, name, x, PosY(y, pos), color)
}

// Note draws a notehead at staff position pos with its left edge at x,
// including ledger lines, an optional accidental ("sharp", "flat", "natural",
// "doublesharp", "doubleflat")
// and a stem unless it is a whole note. accidentalShift moves the accidental
// further left (in pixels), for when another notehead is in the way.
func (e *Engraver) Note(buf *renderer.CommandBuffer, notehead string, x, y float32, pos int, accidental string, accidentalShift float32, color renderer.Color) {
	g, ok := e.MusicFont.GetGlyph(notehead)
	if !ok {
		return
	}
	defaults := e.MusicFont.EngravingDefaults
	noteY := PosY(y, pos)
	width := ss(g.BBox.Width())

	// Ledger lines
	ext := ss(defaults.LegerLineExtension)
	ledger := func(p int) {
		ly := PosY(y, p)
		buf.AddCommand(renderer.NewLineCommand(renderer.Vector2{X: x - ext, Y: ly}, renderer.Vector2{X: x + width + ext, Y: ly}, ss(defaults.LegerLineThickness), color))
	}
	for p := -2; p >= pos; p -= 2 {
		ledger(p)
	}
	for p := 10; p <= pos; p += 2 {
		ledger(p)
	}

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
		buf.AddCommand(renderer.NewLineCommand(renderer.Vector2{X: sx, Y: sy}, renderer.Vector2{X: sx, Y: ey}, stemThickness, color))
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
