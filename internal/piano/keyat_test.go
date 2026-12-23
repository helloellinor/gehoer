package piano

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// topMiddle is the middle of what a finger aims at on key k: the top of a
// black key, and of a white one the broad part in front of the black keys,
// which hide some of the narrow part behind.
func topMiddle(k Key) rl.Vector3 {
	z0 := k.Z0
	if !k.Black {
		z0 = -KeyLen + BlackLen
	}
	return rl.NewVector3((k.X0+k.X1)/2, k.Y1, (z0+k.Z1)/2)
}

// Each key is found where it is seen: its middle is put onto the picture
// by the camera, and KeyAt must find the way back to the same key.
func TestKeyAt(t *testing.T) {
	views := []struct {
		what    string
		w, h    int32
		octaves int
	}{
		{"upright", 750, 500, 1},
		{"lying", 1800, 450, 2},
	}
	for _, v := range views {
		w, h := float32(v.w), float32(v.h)
		if n := Octaves(w / h); n != v.octaves {
			t.Fatalf("%s: %d octaves", v.what, n)
		}
		// two pixels to each unit of the canvas, as on a sharp screen,
		// and not in the canvas's corner
		r := rl.NewRectangle(30, 400, w/2, h/2)
		cam := Camera(w / h)
		for _, k := range OctaveKeys[v.octaves] {
			p := rl.GetWorldToScreenEx(topMiddle(k), cam,
				v.w, v.h)
			pt := rl.NewVector2(r.X+p.X/2, r.Y+p.Y/2)
			if got := KeyAt(pt, r, v.w, v.h); got != k.Pitch {
				t.Errorf("%s: %v is key %d, want %d",
					v.what, pt, got, k.Pitch)
			}
		}
		outside := rl.NewVector2(r.X-1, r.Y+r.Height/2)
		if got := KeyAt(outside, r, v.w, v.h); got != -1 {
			t.Errorf("%s: key %d beside the piano",
				v.what, got)
		}
		middle := rl.NewVector2(r.X+r.Width/2, r.Y+r.Height/2)
		if got := KeyAt(middle, r, 0, 0); got != -1 {
			t.Errorf("%s: key %d with no picture",
				v.what, got)
		}
	}
}
