package piano

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// notches are the sides where a black key reaches into a white one, by
// the white key's place in the octave.
var notches = map[int]string{0: "right", 2: "left right", 4: "left",
	5: "right", 7: "left right", 9: "left right", 11: "left"}

// Wherever a black key reaches into a white one, the white one is cut
// away beside it, with the same gap everywhere, so the two never lie in
// each other. Where none does, the white key is as broad at the back as
// at the front.
func TestWhiteKeysCutAway(t *testing.T) {
	for n := 1; n <= 2; n++ {
		for _, k := range OctaveKeys[n] {
			if !k.Black {
				checkCut(t, n, k)
			}
		}
	}
}

// checkCut holds the white key k of a piano of n octaves against the
// black keys beside it.
func checkCut(t *testing.T, n int, k Key) {
	x0, x1 := k.X0, k.X1 // its sides at the back, as they should be
	sides := ""
	for _, b := range OctaveKeys[n] {
		if !b.Black || b.X1 < k.X0 || b.X0 > k.X1 {
			continue
		}
		if b.X0+b.X1 < k.X0+k.X1 {
			x0, sides = b.X1+KeyGap, "left"
		} else if x1 = b.X0 - KeyGap; sides == "" {
			sides = "right"
		} else {
			sides += " right"
		}
	}
	if want := notches[k.Pitch%12]; sides != want {
		t.Errorf("%d octaves, key %d: black keys %s, want %s",
			n, k.Pitch, sides, want)
	}
	off := math.Abs(float64(k.BX0-x0)) + math.Abs(float64(k.BX1-x1))
	if off > 1e-5 {
		t.Errorf("%d octaves, key %d: from %.3f to %.3f at the back,"+
			" want %.3f to %.3f", n, k.Pitch, k.BX0, k.BX1, x0, x1)
	}
}

// The key found under a point is the key drawn there: all over the
// picture KeyAt is held against the blocks the keys are built of, so
// also along the edges where the white keys are cut away.
func TestKeyAtFindsTheKeyDrawn(t *testing.T) {
	for _, v := range []struct{ w, h int32 }{{750, 500}, {1800, 450}} {
		r := rl.NewRectangle(0, 0, float32(v.w), float32(v.h))
		n := Octaves(r.Width / r.Height)
		cam := Camera(r.Width / r.Height)
		seen := map[int]bool{}
		for i := range (v.w / 2) * (v.h / 3) {
			p := rl.NewVector2(float32(i%(v.w/2)*2+1),
				float32(i/(v.w/2)*3+1))
			want := drawnAt(n, rl.GetScreenToWorldRayEx(p, cam,
				v.w, v.h))
			if want < 0 {
				continue // between the keys, or on the case
			}
			seen[want] = true
			if got := KeyAt(p, r, v.w, v.h); got != want {
				t.Fatalf("%d octaves: key %d at %v, want %d",
					n, got, p, want)
			}
		}
		if len(seen) != len(OctaveKeys[n]) {
			t.Errorf("%d octaves: %d keys seen, want %d", n,
				len(seen), len(OctaveKeys[n]))
		}
	}
}

// A finger that lands in the gap between two keys presses one of them:
// from end to end of the piano there is no dead strip.
func TestNoDeadStrip(t *testing.T) {
	const w, h, step = 1800, 450, KeyGap / 2
	r := rl.NewRectangle(0, 0, w, h)
	cam := Camera(float32(w) / h)
	for _, z := range []float32{-4.9, -3.5, -2, -1.8, -1, -0.1} {
		for x := float32(0.02); x < CaseWide(2)-0.02; x += step {
			at := rl.NewVector3(x, KeyH, z)
			p := rl.GetWorldToScreenEx(at, cam, w, h)
			if KeyAt(p, r, w, h) < 0 {
				t.Fatalf("no key at %v, %v", at, p)
			}
		}
	}
}

// drawnAt is the key of n octaves whose block the ray meets first, or -1.
func drawnAt(n int, ray rl.Ray) int {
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
	for _, k := range OctaveKeys[n] {
		pitch = k.Pitch
		KeyBoxes(k, meet)
	}
	return first
}
