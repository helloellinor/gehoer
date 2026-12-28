package notation

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// sizes are some sizes notes are drawn at: with no pixels to keep to, and
// on pixels that do not begin where the drawing does.
var sizes = []Size{
	{Space: 20},
	{Space: 16.5, Pixels: PixelsAt(2, 0.3, 0.7)},
	{Space: 9.1, Pixels: PixelsAt(1.37, 11.8, 5.25)},
}

// PixelsAt are pixels of scale to one of the drawing's, which begins at
// x, y among them.
func PixelsAt(scale, x, y float32) Pixels {
	return Pixels{scale: scale, offset: rl.NewVector2(x, y)}
}

// whole tells whether v lies on the edge of a screen's pixel.
func whole(v, scale, offset float32) bool {
	at := float64(v*scale + offset)
	return scale == 0 || math.Abs(at-math.Round(at)) < 0.01
}

// A stem up has its outer side at the head's right, a stem down at its
// left, and both sides and the end lie on whole pixels. The flag begins at
// the stem's outer end, and a beam goes from the outer side of the first
// stem to the outer side of the last.
func TestStemFlagAndBeamMeet(t *testing.T) {
	for _, s := range sizes {
		for _, up := range []bool{true, false} {
			var from, to Stem
			r := drawn(func(e *Engraver, b *CommandBuffer) {
				from = e.Stemmed(b, "noteheadBlack", 50.3, 90.4,
					up, s, black)
				to = e.Stemmed(b, "noteheadBlack", 91.9, 90.4,
					up, s, black)
				e.Flag(b, 1, from, s, black)
				e.Flag(b, 2, from, s, black)
				e.Beam(b, from, to, 0, s, black)
				e.Beam(b, from, to, 1, s, black)
			})
			p := s.Pixels
			for _, v := range []float32{from.Left, from.Right,
				to.Left, to.Right} {
				if !whole(v, p.scale, p.offset.X) {
					t.Errorf("%v, up %v: a side at %v is "+
						"inside a pixel", s, up, v)
				}
			}
			if !whole(from.End, p.scale, p.offset.Y) {
				t.Errorf("%v, up %v: the end is inside a pixel",
					s, up)
			}
			// the head is one space wide (newTestEngraver)
			head, side := r.glyphs[0].x, from.Left
			if up {
				head, side = head+s.Space, from.Right
			}
			if !near(head, side) {
				t.Errorf("%v, up %v: the head's side is at %v, "+
					"the stem's at %v", s, up, head, side)
			}
			for i, want := range map[bool][2]rune{
				true: {'1', '2'}, false: {'3', '4'}}[up] {
				f := r.glyphs[2+i]
				if f.r != want || !near(f.x, from.Left) ||
					!near(f.baseline, from.End) {
					t.Errorf("%v, up %v: flag %c at %v, %v; "+
						"want %c at %v, %v", s, up, f.r,
						f.x, f.baseline, want, from.Left,
						from.End)
				}
			}
			first, second := r.lines[2], r.lines[3]
			if first.from.X != from.Left || first.to.X != to.Right {
				t.Errorf("%v, up %v: the beam goes from %v to %v, "+
					"its stems from %v to %v", s, up,
					first.from.X, first.to.X, from.Left, to.Right)
			}
			in := float32(1)
			if !up {
				in = -1
			}
			if !near(first.from.Y-in*first.thick/2, from.End) {
				t.Errorf("%v, up %v: the beam does not cover "+
					"its stems' ends", s, up)
			}
			between := in*(second.from.Y-first.from.Y) - first.thick
			if between <= 0 {
				t.Errorf("%v, up %v: the beams are not apart: %v",
					s, up, between)
			}
		}
	}
}
