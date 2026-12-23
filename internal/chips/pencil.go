package chips

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// DrawPencil draws a pencil s long, centred on (cx, cy), lying from bottom
// left to top right: its body, a gap, the sharpened tip.
func DrawPencil(cx, cy, s float32, ink rl.Color) {
	d := rl.NewVector2(0.7071, -0.7071) // along it, towards its end
	n := rl.NewVector2(0.7071, 0.7071)  // across it
	w := s * 0.12                       // half its width
	at := func(along, across float32) rl.Vector2 {
		return rl.NewVector2(cx+d.X*along+n.X*across,
			cy+d.Y*along+n.Y*across)
	}
	end, neck, tip := s/2, -s/2+s*0.32, -s/2
	body := []rl.Vector2{
		at(end, -w), at(neck, -w), at(neck, w),
		at(end, -w), at(neck, w), at(end, w),
	}
	look.DrawTriangles(body, ink)
	look.DrawTriangles([]rl.Vector2{
		at(neck-s*0.06, -w), at(tip, 0), at(neck-s*0.06, w),
	}, ink)
}
