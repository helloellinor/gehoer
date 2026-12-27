package piano

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A board that begins on another key than c has the piano's own keys, each
// a half step over the one before, and is drawn and hit as they are.
func TestBoards(t *testing.T) {
	for first := range 7 {
		for _, whites := range []int{9, 14} {
			b := Board{First: first, Whites: whites, Angle: 34}
			tones := b.Range(60)
			seen := map[int]bool{}
			for _, k := range b.Keys() {
				seen[k.Pitch] = true
				pc := (tones.Lo + k.Pitch) % 12
				if k.Black != (notches[pc] == "") {
					t.Errorf("%v: key %d has the wrong colour",
						b, k.Pitch)
				}
				if k.X0 < -0.2 || k.X1 > b.wide()+0.2 ||
					k.Pitch < 0 || k.Pitch > 23 {
					t.Errorf("%v: %+v is off the case", b, k)
				}
			}
			if n := tones.Hi - tones.Lo + 1; len(seen) != n {
				t.Errorf("%v: %d keys, want %d", b, len(seen), n)
			}
			hitAll(t, b)
		}
	}
}

// hitAll presses the middle of every key's top.
func hitAll(t *testing.T, b Board) {
	t.Helper()
	const w, h = 1500, 900
	r := rl.NewRectangle(0, 0, w, h)
	cam := b.Camera(float32(w) / h)
	for _, k := range b.Keys() {
		p := rl.GetWorldToScreenEx(topMiddle(k), cam, w, h)
		if got := b.KeyAt(p, r, w, h); got != k.Pitch {
			t.Errorf("%v: key %d hit, want %d", b, got, k.Pitch)
		}
	}
	if d := b.Drawn(r); math.Abs(float64(d.X+d.Width/2-w/2)) > 2 {
		t.Errorf("%v: drawn at %v, off the middle", b, d)
	}
}
