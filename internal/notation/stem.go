package notation

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// The one way a note with a stem is drawn, on the staff and in rhythm. The
// music font says where a stem is fixed to each head and each flag to a
// stem (its anchors), and how thick stems and beams are. The stem is set
// on whole pixels first; the head, the flag and the beams are then set by
// the stem, so they meet at every size.

// StemLength is how far a stem reaches from the middle of its head, in
// staff spaces: an octave.
const StemLength = 3.5

// Size is how large notes are drawn, and on which pixels.
type Size struct {
	Space  float32 // a staff space, in pixels of the drawing
	Pixels Pixels
}

// px is a measure of the font's, in staff spaces, at this size.
func (s Size) px(spaces float64) float32 { return s.Space * float32(spaces) }

// Stem is where a stem stands: its two sides, and its far end, which is
// its top when the stem goes up.
type Stem struct {
	Left, Right, End float32
	Up               bool
}

// Stemmed draws a head with its stem. The head's left edge is at x, or up
// to half a screen's pixel beside it, and its middle at y. A stem up
// stands flush with the head's right side, a stem down with its left.
func (e *Engraver) Stemmed(buf *CommandBuffer, head string, x, y float32,
	up bool, s Size, color rl.Color) Stem {
	g, ok := e.MusicFont.GetGlyph(head)
	if !ok {
		return Stem{}
	}
	thick := s.Pixels.Thick(s.px(e.MusicFont.EngravingDefaults.StemThickness))
	anchor, side, length := "stemDownNW", float32(1), s.px(StemLength)
	if up {
		anchor, side, length = "stemUpSE", -1, -length
	}
	a := g.Anchors[anchor]
	flush := s.Pixels.X(x + s.px(a[0])) // the side the head ends at
	e.glyphAt(buf, head, flush-s.px(a[0]), y, s.Space, color)

	mid := flush + side*thick/2
	end := s.Pixels.Y(y + length)
	buf.AddCommand(NewLineCommand(
		rl.Vector2{X: mid, Y: y - s.px(a[1])},
		rl.Vector2{X: mid, Y: end}, thick, color))
	return Stem{Left: min(flush, flush+side*thick),
		Right: max(flush, flush+side*thick), End: end, Up: up}
}

// Flag draws the flag of an eighth (1) or a sixteenth (2) on a stem: from
// its far end, over its whole thickness.
func (e *Engraver) Flag(buf *CommandBuffer, flags int, stem Stem, s Size,
	color rl.Color) {
	name, anchor := "flag8th", "Down"
	if flags == 2 {
		name = "flag16th"
	}
	corner := "stemDownSW"
	if stem.Up {
		anchor, corner = "Up", "stemUpNW"
	}
	g, ok := e.MusicFont.GetGlyph(name + anchor)
	if !ok {
		return
	}
	a := g.Anchors[corner]
	e.glyphAt(buf, g.Name, stem.Left-s.px(a[0]), stem.End+s.px(a[1]),
		s.Space, color)
}

// Beam draws a beam from one stem to another, from the outer side of the
// first to the outer side of the last. The first beam (level 0) covers
// their ends; the next lies nearer the heads.
func (e *Engraver) Beam(buf *CommandBuffer, from, to Stem, level int,
	s Size, color rl.Color) {
	d := e.MusicFont.EngravingDefaults
	thick := s.Pixels.Thick(s.px(d.BeamThickness))
	in := thick/2 +
		float32(level)*(thick+s.Pixels.Thick(s.px(d.BeamSpacing)))
	if !from.Up {
		in = -in
	}
	buf.AddCommand(NewLineCommand(
		rl.Vector2{X: from.Left, Y: from.End + in},
		rl.Vector2{X: to.Right, Y: from.End + in}, thick, color))
}

// InkSize is how wide and tall a glyph's ink is, where a staff space is
// space: 0 if the glyph is unknown.
func (e *Engraver) InkSize(name string, space float32) (w, h float32) {
	g, ok := e.MusicFont.GetGlyph(name)
	if !ok {
		return 0, 0
	}
	return space * float32(g.BBox.Width()), space * float32(g.BBox.Height())
}

// Ink draws a glyph with the top left corner of its ink at x, y.
func (e *Engraver) Ink(buf *CommandBuffer, name string, x, y, space float32,
	color rl.Color) {
	g, ok := e.MusicFont.GetGlyph(name)
	if !ok {
		return
	}
	e.glyphAt(buf, name, x-space*float32(g.BBox.SW[0]),
		y+space*float32(g.BBox.NE[1]), space, color)
}
