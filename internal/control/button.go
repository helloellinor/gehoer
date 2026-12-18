package control

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Button is a thing to press: where it lies, what it says, and the key
// on the Mac's keyboard that presses it too.
type Button struct {
	Rect  rl.Rectangle
	Label string
	Key   string
	// Corners is an own radius per corner, for shapes that follow the
	// screen.
	Corners look.Corners
	// OnPanel lies on a dock or panel: drawn light on the darker panel.
	OnPanel bool
	// Size is the text size, when a group of buttons shares one; 0
	// fits the button alone.
	Size float32
}

// Row splits a rectangle into n control rects of equal width, a pad
// between them. Use it to lay a line of pressables in a panel or dock.
func Row(r rl.Rectangle, n int) []rl.Rectangle {
	w := (r.Width - float32(n-1)*look.Pad) / float32(n)
	out := make([]rl.Rectangle, n)
	for i := range out {
		x := r.X + float32(i)*(w+look.Pad)
		out[i] = rl.NewRectangle(x, r.Y, w, r.Height)
	}
	return out
}
