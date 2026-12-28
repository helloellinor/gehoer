package notation

import (
	"math"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Pixels is how the screen's own pixels lie under what is drawn. A thin
// upright line that begins inside a pixel is smeared over two, and beside
// a note's head it then seems to stand off it. So a line is moved to the
// nearest whole pixel, and what is joined to it is moved with it.
//
// The zero Pixels moves nothing.
type Pixels struct {
	scale  float32    // screen pixels to one pixel of the drawing
	offset rl.Vector2 // where the drawing's zero is, in screen pixels
}

// PixelsUnder are the pixels under what camera c draws.
func PixelsUnder(c rl.Camera2D) Pixels {
	d := look.DrawScale()
	return Pixels{scale: c.Zoom * d, offset: rl.NewVector2(
		(c.Offset.X-c.Target.X*c.Zoom)*d,
		(c.Offset.Y-c.Target.Y*c.Zoom)*d)}
}

// X is the edge between two pixels that is nearest to x.
func (p Pixels) X(x float32) float32 { return p.nearest(x, p.offset.X) }

// Y is the edge between two pixels that is nearest to y.
func (p Pixels) Y(y float32) float32 { return p.nearest(y, p.offset.Y) }

func (p Pixels) nearest(v, offset float32) float32 {
	if p.scale == 0 {
		return v
	}
	return (round(v*p.scale+offset) - offset) / p.scale
}

// Thick is a line's thickness in whole pixels, one at least.
func (p Pixels) Thick(t float32) float32 {
	if p.scale == 0 {
		return t
	}
	return max(1, round(t*p.scale)) / p.scale
}

func round(v float32) float32 {
	return float32(math.Floor(float64(v) + 0.5))
}
