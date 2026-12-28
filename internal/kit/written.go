package kit

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Written is a text as it was written: in which font, what, from where, how
// high its line is on the canvas, and in which colour.
type Written struct {
	Font   rl.Font
	Text   string
	X, Y   float32
	Size   float32
	Colour rl.Color
}

// written is told of each text; nil but in tests.
var written func(Written)

// OnWritten has f told of each text that is written, for tests; nil for
// nobody.
func OnWritten(f func(Written)) { written = f }

// Write writes s as it is, from (x, y), its line size high on the canvas.
// Every text on the screen is written here.
func Write(f rl.Font, s string, x, y, size float32, c rl.Color) {
	if written != nil {
		written(Written{f, s, x, y, size, c})
	}
	rl.DrawTextEx(f, s, rl.NewVector2(x, y), size, 0, c)
}

// Ink is the box round what is seen of the text, without the empty room its
// font keeps round the letters. It is empty for a text of spaces.
func (w Written) Ink() rl.Rectangle {
	k := w.Size / float32(max(1, w.Font.BaseSize))
	x := w.X
	var left, top, right, bottom float32
	seen := false
	for _, r := range w.Text {
		info := rl.GetGlyphInfo(w.Font, r)
		ink := rl.GetGlyphAtlasRec(w.Font, r)
		if ink.Width > 0 && ink.Height > 0 && r != ' ' {
			l := x + float32(info.OffsetX)*k
			t := w.Y + float32(info.OffsetY)*k
			if !seen {
				left, top, seen = l, t, true
				bottom = t
			}
			left, top = min(left, l), min(top, t)
			right = max(right, l+ink.Width*k)
			bottom = max(bottom, t+ink.Height*k)
		}
		wide := float32(info.AdvanceX)
		if wide == 0 {
			wide = ink.Width
		}
		x += wide * k
	}
	return rl.NewRectangle(left, top, right-left, bottom-top)
}
