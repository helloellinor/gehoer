package notation

import (
	"math"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Band is how far to the left and right a band round some notes reaches:
// the field of colour behind what is asked. Begin with NewBand, cover each
// note, and ask for the Ends.
type Band struct{ left, right float32 }

// NewBand is a band that covers nothing yet.
func NewBand() Band {
	return Band{float32(math.Inf(1)), float32(math.Inf(-1))}
}

// CoverHead has the band cover a head whose left edge is at x, and the
// ledger lines that reach out past it, but no accidental.
func (b *Band) CoverHead(x, headWidth float32) {
	ledger := StaffSpacesToPixels(0.4)
	b.left = min(b.left, x-ledger)
	b.right = max(b.right, x+headWidth+ledger)
}

// Cover has the band cover a note with its accidental.
func (e *Engraver) Cover(b *Band, n Note, headWidth float32) {
	b.CoverHead(n.X, headWidth)
	if w := e.AccidentalWidth(n.Accidental); w > 0 {
		b.left = min(b.left, n.X-w-n.Shift)
	}
}

// Ends are where the band begins and ends, with the same air on both
// sides of what it covers.
func (b Band) Ends() (left, right float32) {
	pad := StaffSpacesToPixels(0.6)
	return b.left - pad, b.right + pad
}

// BandRect is a band from left to right on a staff whose bottom line is at
// y: tall enough for every height a note can land on, so its place gives
// nothing away.
func BandRect(left, right, y float32) rl.Rectangle {
	top := y - StaffSpacesToPixels(4+3.5)
	bottom := y + StaffSpacesToPixels(3.5)
	return rl.NewRectangle(left, top, right-left, bottom-top)
}

// DrawBand draws the band under the notes, with corners as round as the
// buttons'. It goes straight to the screen: draw it before the buffer is
// executed, so the notes lie on top.
func DrawBand(r rl.Rectangle, fill rl.Color) {
	roundness := 2 * look.Small / min(r.Width, r.Height)
	rl.DrawRectangleRounded(r, roundness, 8, fill)
}
