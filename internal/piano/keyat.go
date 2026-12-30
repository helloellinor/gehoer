package piano

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// KeyAt is the key under the point pt of the canvas, on the board drawn
// in the view r with a picture of w by h pixels (Surface.Size); -1 when
// there is none, or before the first picture is drawn.
//
// The picture is flat and the piano is not, so the point is turned round
// into a ray: the line from the eye through that pixel and on into the
// model. It may go through several keys' blocks, a black key's and the
// white one's behind it. The nearest is the one seen, and so the one
// pressed. A ray that slips down between the blocks is given the key
// whose whole box it meets, so there is no dead strip between two keys.
func (b Board) KeyAt(pt rl.Vector2, r rl.Rectangle, w, h int32) int {
	if w == 0 || !rl.CheckCollisionPointRec(pt, r) {
		return -1
	}
	u := (pt.X - r.X) / r.Width * float32(w)
	v := (pt.Y - r.Y) / r.Height * float32(h)
	aspect := float32(w) / float32(h)
	ray := rl.GetScreenToWorldRayEx(rl.NewVector2(u, v),
		b.Camera(aspect), w, h)
	keys := b.in(aspect).Keys()
	if k := firstMet(ray, keys, KeyBoxes); k >= 0 {
		return k
	}
	return firstMet(ray, keys, wholeBox)
}

// A blocksOf gives box each of the blocks key k is taken to be.
type blocksOf func(k Key, box func(x0, x1, y0, y1, z0, z1 float32,
	bevel [4]float32, taper float32, under bool))

// wholeBox is a key as one block, the white ones not cut away and so
// broad that they touch.
func wholeBox(k Key, box func(x0, x1, y0, y1, z0, z1 float32,
	bevel [4]float32, taper float32, under bool)) {
	box(k.X0-KeyGap, k.X1+KeyGap, k.Y0, k.Y1, k.Z0, k.Z1,
		[4]float32{}, 0, false)
}

// firstMet is the key with the block the ray meets first, or -1.
func firstMet(ray rl.Ray, keys []Key, blocks blocksOf) int {
	first, nearest := -1, float32(math.MaxFloat32)
	pitch := 0
	meet := func(x0, x1, y0, y1, z0, z1 float32,
		_ [4]float32, _ float32, _ bool) {
		hit := rl.GetRayCollisionBox(ray, rl.NewBoundingBox(
			rl.NewVector3(x0, y0, z0), rl.NewVector3(x1, y1, z1)))
		if hit.Hit && hit.Distance < nearest {
			first, nearest = pitch, hit.Distance
		}
	}
	for _, k := range keys {
		pitch = k.Pitch
		blocks(k, meet)
	}
	return first
}
