package menus

import (
	"gehoer/internal/control"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The lesson list and the settings page are one pattern: rows of the same
// shape, a label on the left and a control at the right end, «Lytt» on a
// lesson and the value on a setting, of the same size. On the Mac the rows
// stand inside the margin, from the same height down; on a phone they fill
// the room under the header. The game's list of a Vekeprøve's answers
// has rows of the same shape, so their sizes and corners are exported.

// MacRowH is the height of a menu row on the Mac.
const MacRowH = 44

// MacRowStep is a major third over a row: 55.4, from one row's top to
// the next's on the Mac.
const MacRowStep = MacRowH * look.MajorThird

// RowH is the height of every row in a menu list with fingers: the
// lessons and the settings alike. The list scrolls when they do not
// fit. A half step over a control: 105.9.
const RowH = control.ControlH * look.Semitone

// RowCorners are a menu row's corners.
func RowCorners(r rl.Rectangle) look.Corners {
	if look.Touch {
		return look.ScreenCornersOr(r, control.PanelRound)
	}
	return material.RoundCorners(r, 0.3)
}

// controlSize is the text size in a row's control.
func controlSize() float32 {
	if look.Touch {
		return 22
	}
	return 18
}

// rowControl is the control at the right end of a menu row: the same gap
// all round to the row's edge, as wide as the widest word it can hold.
func rowControl(row rl.Rectangle) (rl.Rectangle, look.Corners) {
	w := float32(0)
	for _, v := range []string{"Lytt", "Nynorsk", "Bokmål", "På", "Av"} {
		w = max(w, kit.MeasureLabel(v, controlSize()))
	}
	w += 2 * controlSize()
	in := min(14, row.Height*0.18)
	r := rl.NewRectangle(row.X+row.Width-in-w, row.Y+in, w, row.Height-2*in)
	c := RowCorners(row) // concentric with the row's
	for k := range c {
		c[k] = max(look.Small/2, c[k]-in)
	}
	return r, c
}
