package look

import rl "github.com/gen2brain/raylib-go/raylib"

// Union is the smallest rectangle round all of rs.
func Union(rs ...rl.Rectangle) rl.Rectangle {
	if len(rs) == 0 {
		return rl.Rectangle{}
	}
	r0 := rs[0]
	x0, y0, x1, y1 := r0.X, r0.Y, r0.X+r0.Width, r0.Y+r0.Height
	for _, r := range rs[1:] {
		x0, y0 = min(x0, r.X), min(y0, r.Y)
		x1, y1 = max(x1, r.X+r.Width), max(y1, r.Y+r.Height)
	}
	return rl.NewRectangle(x0, y0, x1-x0, y1-y0)
}
