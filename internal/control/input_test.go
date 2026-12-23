package control

import (
	"testing"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Two pads, a finger on each: when one finger is lifted, its own pad is
// let go and the other is still held. In the rhythm page each hand may
// have a half note to hold, and one often ends before the other.
//
// raylib counts the fingers as one mouse button, which is down until the
// last of them is lifted.
func TestEachFingerHoldsItsOwnPad(t *testing.T) {
	// the window as big as the canvas: a finger's pixel is its point
	size := func() (float32, float32) {
		return look.ScreenWidth, look.ScreenHeight
	}
	old := look.SetDisplay(look.Display{WindowSize: size})
	var on []rl.Vector2 // the fingers on the glass
	touchCount = func() int32 { return int32(len(on)) }
	touchAt = func(i int32) rl.Vector2 { return on[i] }
	defer func() {
		look.SetDisplay(old)
		touchCount, touchAt = rl.GetTouchPointCount, rl.GetTouchPosition
	}()

	pads := []Button{
		{Rect: rl.NewRectangle(500, 300, 400, 200)}, // the right hand's
		{Rect: rl.NewRectangle(80, 300, 400, 200)},  // the left hand's
	}
	right, left := rl.NewVector2(700, 400), rl.NewVector2(200, 400)
	// slid a little off the pad while it was held: still that hand's
	slid := rl.NewVector2(180, 520)
	for _, c := range []struct {
		name        string
		on          []rl.Vector2
		right, left bool
	}{
		{"both fingers down", []rl.Vector2{left, right}, true, true},
		{"the left one lifted", []rl.Vector2{right}, true, false},
		{"the right one lifted", []rl.Vector2{left}, false, true},
		{"slid off the pad", []rl.Vector2{slid}, false, true},
		{"none left", nil, false, false},
	} {
		on = c.on
		r, l := HeldOf(pads, 0), HeldOf(pads, 1)
		if r != c.right || l != c.left {
			t.Errorf("%s: right held %v, left held %v, want %v, %v",
				c.name, r, l, c.right, c.left)
		}
	}
}
