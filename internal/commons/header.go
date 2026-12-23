package commons

import (
	"gehoer/internal/control"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The top of a page behind home: its title, the way back, and the room for
// what is under them. Where they stand is worked out in internal/layout.

// CanvasNow is the canvas as the window and the phone make it now. cutout
// gives the camera hole in window pixels: left, top, right, bottom, all 0
// where there is none. It may be nil.
func CanvasNow(cutout func() [4]float32) layout.Canvas {
	scale, offset := look.ViewScale()
	c := layout.Canvas{
		W:         look.ScreenWidth,
		H:         look.ScreenHeight,
		Scale:     scale,
		TextScale: look.TextScale(),
		Corner:    look.ScreenCorner() / scale,
	}
	if cutout == nil {
		return c
	}
	h := cutout()
	if h[2] <= h[0] || h[3] <= h[1] {
		return c
	}
	// on the canvas, widened by a gap
	c.Hole = rl.NewRectangle((h[0]-offset.X)/scale-look.Pad,
		(h[1]-offset.Y)/scale-look.Pad,
		(h[2]-h[0])/scale+2*look.Pad,
		(h[3]-h[1])/scale+2*look.Pad)
	return c
}

// Canvas is the canvas as it is now (CanvasNow).
func (s *State) Canvas() layout.Canvas { return CanvasNow(s.Cutout) }

// HeaderOf is the header a screen has.
func HeaderOf(s Screen) layout.HeaderStyle {
	switch s {
	case ScreenHome, ScreenResult, ScreenReviewDone, ScreenGameOver:
		return layout.HomeHeader
	case ScreenExercise:
		return layout.ExerciseHeader
	}
	return layout.MenuPageHeader
}

// TopBar is the panel along the top of the phone's home screen.
func (s *State) TopBar() layout.Header {
	return layout.LayHeader(s.Canvas(), layout.HomeHeader, false)
}

// PageRoom is the room under a page's title: on a phone clear of the camera
// hole, on the Mac from the first row's top to the margin.
func (s *State) PageRoom() rl.Rectangle {
	c := s.Canvas()
	if !look.Touch {
		return layout.MacRoom(c, look.Margin)
	}
	// every style of menu header is as high: only the title differs
	h := layout.LayMenuHeader(c, layout.MenuPageHeader)
	return c.MenuRoom(h.Bottom() + look.Pad)
}

// BackButton is the phone's back button, in the top left corner, its outer
// corner alongside the screen's; on the Mac it is empty: Escape goes back,
// and the corner is the title's (EscButton).
func (s *State) BackButton() control.Button {
	if !look.Touch {
		return control.Button{}
	}
	return s.TopBar().Back
}

// EscButton is the Mac's small back button under a title (Esc), with its
// key, esc, in its corner, as the other buttons show theirs: not everyone
// knows Escape goes back. A press on it is taken as Escape.
func (s *State) EscButton() control.Button {
	return control.Button{Rect: s.Esc, Label: "‹", Key: "esc"}
}

// DrawEsc draws the Mac's small back button.
func (s *State) DrawEsc() {
	control.Draw(s, s.EscButton(), look.ButtonFill, look.Ink, true)
}

// DrawPageHeader draws a page's title and the way back: on a phone in a
// panel along the top, with the back button; on the Mac in the top left, the
// esc button under.
func (s *State) DrawPageHeader(title string) {
	if !look.Touch {
		const size = layout.MacMenuTitle
		y := layout.MacTitleY(s.TitleFont, size, look.TextScale())
		s.Title(title, look.Margin, y, size, look.Ink)
		s.DrawEsc()
		return
	}
	h := layout.LayMenuHeader(s.Canvas(), HeaderOf(s.Screen))
	look.DrawShape(h.Panel, h.Corners, material.HeadColour())
	control.Draw(s, s.BackButton(), look.ButtonFill, look.Ink, true)
	x := h.TitleX
	right := look.ScreenWidth - look.Pad
	// smaller until it fits beside the back button, never cut off; kept on
	// the same middle
	size := h.TitleSize
	for size > 16 && s.WidthIn(s.TitleFont, s.Tr(title), size) > right-x {
		size--
	}
	y := h.TitleY + (h.TitleSize-size)*look.TextScale()/2
	s.Title(title, x, y, size, look.Ink)
}
