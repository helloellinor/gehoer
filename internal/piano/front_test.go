package piano

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The wood in front of the keys is the foot of the piano as it is drawn:
// the same bottom edge, and inside its sides.
func TestFront(t *testing.T) {
	const near = 1.5 // Drawn finds the corners in a small picture
	for _, b := range []Board{{}, {Whites: 8, Angle: 40},
		{First: 2, Whites: 12}} {
		for _, r := range []rl.Rectangle{
			rl.NewRectangle(100, 200, 900, 300),
			rl.NewRectangle(20, 900, 760, 700),
		} {
			// two pixels a unit, as on a Retina screen
			f := b.frontIn(r, int32(2*r.Width), int32(2*r.Height))
			d := b.Drawn(r)
			foot, seen := f.Y+f.Height, d.Y+d.Height
			if foot < seen-near || foot > seen+near {
				t.Errorf("%v in %v: the wood ends at %.1f, "+
					"the piano at %.1f", b, r, foot, seen)
			}
			if f.X < d.X-near || f.X+f.Width > d.X+d.Width+near ||
				f.Width < 0.9*d.Width {
				t.Errorf("%v in %v: the wood %v is not as "+
					"wide as the piano %v", b, r, f, d)
			}
			if f.Height <= 0 || f.Height > d.Height/2 {
				t.Errorf("%v in %v: the wood is %.1f high", b,
					r, f.Height)
			}
		}
	}
	if f := Front(rl.Rectangle{}); f != (rl.Rectangle{}) {
		t.Errorf("no piano, and yet wood at %v", f)
	}
}
