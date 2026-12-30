package layout

import (
	"gehoer/internal/control"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the panel along the top of the phone's screens stands, with what is
// on it, and the room under it.
// Header is the panel along the top edge.
type Header struct {
	Panel          rl.Rectangle
	Corners        look.Corners
	Back, Stars    control.Button
	TitleX, TitleY float32
	TitleSize      float32
	// TwoRows: the title has a row of its own under the buttons and the
	// counters, upright and where they would leave it too little room.
	TwoRows bool
}

// bottom is the panel's lower edge.
func (h *Header) Bottom() float32 { return h.Panel.Y + h.Panel.Height }

// UnderStars is the room for one more button w wide on a header of two rows,
// at the right end of the title's: all of it on the panel, as far from its
// edge as from the stars over it.
func (h *Header) UnderStars(w float32) rl.Rectangle {
	s := h.Stars.Rect
	top := s.Y + s.Height + look.Small
	return rl.NewRectangle(s.X+s.Width-w, top, w,
		h.Bottom()-look.Small-top)
}

// HeaderStyle is how a page has its header.
type HeaderStyle struct {
	// big is a menu page: the title is larger, and takes the room under
	// it too.
	big bool
	// noSubtitle keeps no room for a line under the title.
	noSubtitle bool
	// counters is the exercise's: the score, and what else is counted,
	// stand beside the title.
	counters bool
}

// The headers there are: the exercise's, the menu pages', and that of home
// and the boards.
var (
	ExerciseHeader = HeaderStyle{noSubtitle: true, counters: true}
	MenuPageHeader = HeaderStyle{big: true, noSubtitle: true}
	HomeHeader     = HeaderStyle{}
)

// TitleSize is the size of the header's title.
func (s HeaderStyle) titleSize() float32 {
	if s.big {
		return menuTitleSize
	}
	return TitleSize
}

// sideMargin is the phone's margin at the sides, as wide as look.Pad.
const sideMargin = 24

// The header's title, and the room kept under it for one more line: how
// tall that line is, and the gap over it. No page has such a line now,
// but the title and what is under it are placed as if it were there.
const TitleSize, SubtitleSize, TitleGap = 32, 20, 8

// menuTitleSize is a menu page's title: it takes the room under it too.
const menuTitleSize = 28 * look.MinorSixth // over a label, 28: 44.4

// headerH is the height of the header panel lying down: a tritone over a
// control, 141.4.
const headerH = control.ControlH * look.Tritone

// twoRowsUnder: lying down, a canvas narrower than this, a tablet's, has no
// room for the title beside the counters.
const twoRowsUnder = 1350

// avoidHole narrows r so it keeps out of the camera hole, from the side the
// hole is on.
func (c Canvas) avoidHole(r rl.Rectangle) rl.Rectangle {
	hole := c.Hole
	if hole.Width <= 0 || !rl.CheckCollisionRecs(r, hole) {
		return r
	}
	mid := hole.X + hole.Width/2
	if mid > c.W/4 && mid < c.W*3/4 {
		// a hole in the top or bottom edge, upright or upside down:
		// not at a side
		return r
	}
	if mid < c.W/2 {
		right := r.X + r.Width
		r.X = max(r.X, hole.X+hole.Width)
		r.Width = right - r.X
	} else {
		r.Width = min(r.X+r.Width, hole.X) - r.X
	}
	return r
}

// LayHeader lays out the top panel in style s; withMode leaves room for the
// direction button in the top right corner, else the stars take that
// corner. Upright, the camera hole sits in the top edge between the two
// corner buttons, and the title has a row below them.
func LayHeader(c Canvas, s HeaderStyle, withMode bool) Header {
	h := Header{TitleSize: s.titleSize()}
	const small = look.Small
	inner := c.fit(look.Pad)
	rowH := float32(headerH)
	if c.upright() && c.Hole.Width > 0 && c.Hole.Y < rowH {
		// only a hole in the top edge: upside down it sits at the
		// bottom
		rowH = max(rowH, c.Hole.Y+c.Hole.Height+look.Pad)
	}
	h.Back = control.Button{
		Rect: rl.NewRectangle(look.Pad, look.Pad, 110,
			rowH-2*look.Pad),
		Label:   "‹",
		Corners: look.Corners{inner, small, small, small},
		OnPanel: true}
	// the stars: in the corner, or left of the direction button
	h.Stars = control.Button{
		Rect: rl.NewRectangle(c.W-look.Pad-160, look.Pad, 160,
			rowH-2*look.Pad),
		Corners: look.Corners{small, inner, small, small},
		OnPanel: true}
	if withMode && !c.upright() {
		h.Stars.Rect.X = c.W - look.Pad - 200 - look.Pad - 150
		h.Stars.Rect.Width = 150
		h.Stars.Corners[1] = small
	}
	h.Panel = rl.NewRectangle(0, 0, c.W, rowH)
	h.TwoRows = c.upright() || s.counters && c.W < twoRowsUnder
	if h.TwoRows {
		// under the buttons: the title and the room under it. The
		// gap under the buttons is pad, and so is the one under that
		h.TitleX, h.TitleY = sideMargin+28, rowH
		h.Panel.Height = rowH + h.TitleSize*c.TextScale + TitleGap +
			SubtitleSize*c.TextScale + look.Pad
		if s.noSubtitle {
			h.Panel.Height = rowH + h.TitleSize*c.TextScale +
				look.Pad
		}
	} else {
		h.TitleX = h.Back.Rect.X + h.Back.Rect.Width + look.Pad
		// the title and the room under it, one block, centred in the
		// bar
		h.TitleY = (rowH - (TitleSize+SubtitleSize)*c.TextScale -
			TitleGap) / 2
		if s.noSubtitle {
			h.TitleY = (rowH - h.TitleSize*c.TextScale) / 2
		}
	}
	h.Corners = look.Corners{c.Corner, c.Corner, control.PanelRound,
		control.PanelRound}
	return h
}

// LayMenuHeader is the header of the pages behind the home screen: the
// lesson lists, the statistics, the settings. They show no stars, so upright
// the title stands in the row, beside the back button, and the bar is lower.
func LayMenuHeader(c Canvas, s HeaderStyle) Header {
	h := LayHeader(c, s, false)
	h.Stars = control.Button{}
	if !c.upright() {
		return h
	}
	b := h.Back.Rect
	h.TitleX = b.X + b.Width + look.Pad
	h.TitleY = b.Y + (b.Height-h.TitleSize*c.TextScale)/2
	h.Panel.Height = b.Y + b.Height + look.Pad
	return h
}

// FitStars is the star box b fitted to a number numberW wide, with the common
// gap on each side and room for its corner curve; its right edge stays put.
func FitStars(b control.Button, numberW float32) rl.Rectangle {
	w := numberW + 2*18 + 12
	right := b.Rect.X + b.Rect.Width
	r := b.Rect
	r.Width = w + 2*look.Pad + max(b.Corners[1], b.Corners[2])*(1-0.7071)
	r.X = right - r.Width
	return r
}

// menuRoom is the space for the menu tiles, from top down. It keeps out of
// the camera hole, and leaves the same margin on the other side, so the grid
// stays centred on the screen.
func (c Canvas) MenuRoom(top float32) rl.Rectangle {
	full := rl.NewRectangle(sideMargin, top, c.W-2*sideMargin,
		c.H-top-sideMargin)
	a := c.avoidHole(full)
	in := max(a.X-full.X, (full.X+full.Width)-(a.X+a.Width))
	return rl.NewRectangle(full.X+in, top, full.Width-2*in, full.Height)
}
