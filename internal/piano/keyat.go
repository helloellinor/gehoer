package piano

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// KeyAt is the key under the point pt of the canvas, on the piano drawn
// in the view r with a picture of w by h pixels (Surface.Size); -1 when
// there is none, or before the first picture is drawn.
//
// The picture is flat and the piano is not, so the point is turned round
// into a ray: the line from the eye through that pixel and on into the
// model. It may go through several keys' boxes, a black key's and the
// white one's behind it. The nearest is the one seen, and so the one
// pressed.
func KeyAt(pt rl.Vector2, r rl.Rectangle, w, h int32) int {
	if w == 0 || !rl.CheckCollisionPointRec(pt, r) {
		return -1
	}
	u := (pt.X - r.X) / r.Width * float32(w)
	v := (pt.Y - r.Y) / r.Height * float32(h)
	aspect := float32(w) / float32(h)
	ray := rl.GetScreenToWorldRayEx(rl.NewVector2(u, v),
		Camera(aspect), w, h)
	best, bestDist := -1, float32(math.MaxFloat32)
	for _, k := range OctaveKeys[Octaves(aspect)] {
		box := rl.NewBoundingBox(rl.NewVector3(k.X0, k.Y0, k.Z0),
			rl.NewVector3(k.X1, k.Y1, k.Z1))
		hit := rl.GetRayCollisionBox(ray, box)
		if hit.Hit && hit.Distance < bestDist {
			best, bestDist = k.Pitch, hit.Distance
		}
	}
	return best
}
