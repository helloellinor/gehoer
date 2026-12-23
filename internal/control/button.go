package control

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Button is a thing to press: where it lies, what it says, and the key
// on the Mac's keyboard that presses it too.
type Button struct {
	Rect  rl.Rectangle
	Label string // Back is the way back, drawn as a chevron
	// Key is as it is written on the button: "a", "2", or "mellomrom",
	// "return" and "esc". Two together ("V 2") are only written: the
	// button does not go down with them (KeyHeld).
	Key string
	// Corners gives each corner a radius of its own, for a button that
	// follows the screen's corners. The zero value rounds all alike.
	Corners look.Corners
	// OnPanel is a button on a dock or panel: drawn light, for the
	// panel is darker than the paper.
	OnPanel bool
	// Size is the text size, when a group of buttons shares one. 0 is
	// the size that fits this button alone.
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
