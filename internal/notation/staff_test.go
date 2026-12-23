package notation

import (
	"testing"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// On the Mac the staff begins at its room's left end, and stands in the
// middle of a room higher than the block. On a phone the block is as high
// as the room, and in its middle.
func TestPlaceStaff(t *testing.T) {
	const width, block = 440, BlockBottom - BlockTop
	for _, room := range []rl.Rectangle{
		rl.NewRectangle(40, 150, 500, block),
		rl.NewRectangle(40, 150, 500, 2*block),
	} {
		s := PlaceStaff(width, room)
		if !near(s.ClefX, s.X+12) { // 0.6 of a space
			t.Errorf("the clef is at %v, the staff at %v",
				s.ClefX, s.X)
		}
		top := s.Y - (BlockLine - BlockTop)
		got := s.ToCanvas(rl.NewRectangle(s.X, top, width, block))
		middle := got.Y + got.Height/2
		if want := room.Y + room.Height/2; !near(middle, want) {
			t.Errorf("room %v: the block's middle is at %v, "+
				"want %v", room, middle, want)
		}
		height := float32(block)
		if look.Touch {
			height = room.Height
		} else if s.X != room.X {
			t.Errorf("the staff begins at %v, its room at %v",
				s.X, room.X)
		}
		if !near(got.Height, height) {
			t.Errorf("room %v: the block is %v high, want %v",
				room, got.Height, height)
		}
	}
}

// A key signature's signs stand in a row, a sign's width and 0.2 of a
// space (24 pixels in all) apart, each at its own height; in the F clef
// all of them two positions, one line, lower.
func TestSignature(t *testing.T) {
	at := []int{8, 5, 9}
	for _, down := range []int{0, 2} {
		got := drawn(func(e *Engraver, b *CommandBuffer) {
			e.Signature(b, "sharp", at, down, 50, bottom, black)
		})
		if len(got.glyphs) != len(at) {
			t.Fatalf("%d signs, want %d", len(got.glyphs), len(at))
		}
		for i, g := range got.glyphs {
			x := 50 + float32(i)*24
			y := PosY(bottom, at[i]-down)
			if g.r != '#' || !near(g.x, x) || !near(g.baseline, y) {
				t.Errorf("down %d, sign %d: %q at %v, %v, "+
					"want a sharp at %v, %v", down, i,
					g.r, g.x, g.baseline, x, y)
			}
		}
	}
}

// The band reaches a whole space (20 pixels) past the heads it covers:
// 0.4 for their ledger lines and 0.6 of air. An accidental moves its left
// end out, by the sign's room and how far left it stands.
func TestBand(t *testing.T) {
	e := newTestEngraver()
	for _, c := range []struct {
		name        string
		notes       []Note
		left, right float32
	}{
		{"one head", []Note{{X: 100}}, 80, 140},
		{"two heads", []Note{{X: 100}, {X: 200}}, 80, 240},
		{"from the right", []Note{{X: 200}, {X: 100}}, 80, 240},
		// 100 - 26 for the sign - 12 of air
		{"a sharp", []Note{{X: 100, Accidental: "sharp"}}, 62, 140},
		{"a sharp further out", []Note{{X: 100, Shift: 24,
			Accidental: "sharp"}}, 38, 140},
	} {
		b := NewBand()
		for _, n := range c.notes {
			e.Cover(&b, n, headW)
		}
		left, right := b.Ends()
		if !near(left, c.left) || !near(right, c.right) {
			t.Errorf("%s: from %v to %v, want %v to %v", c.name,
				left, right, c.left, c.right)
		}
	}

	// from 3.5 spaces over the staff to 3.5 under it
	want := rl.NewRectangle(80, bottom-150, 60, 220)
	if got := BandRect(80, 140, bottom); got != want {
		t.Errorf("the band is %v, want %v", got, want)
	}
}
