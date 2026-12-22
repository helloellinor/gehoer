package game

import (
	"gehoer/internal/control"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the panel along the top of the phone's screens stands, with what is
// on it, and the room under it. Pure, as phonelayout.go is.

// headerLayout is the panel along the top edge.
type headerLayout struct {
	panel          rl.Rectangle
	corners        look.Corners
	back, stars    control.Button
	titleX, titleY float32
	titleSize      float32
}

// bottom is the panel's lower edge.
func (h *headerLayout) bottom() float32 { return h.panel.Y + h.panel.Height }

// headerStyle is how a page has its header.
type headerStyle struct {
	// big is a menu page: the title is larger, and takes the room under
	// it too.
	big bool
	// noSubtitle keeps no room for a line under the title.
	noSubtitle bool
}

// The headers there are: the exercise's, the menu pages', and that of home
// and the boards.
var (
	exerciseHeader = headerStyle{noSubtitle: true}
	menuPageHeader = headerStyle{big: true, noSubtitle: true}
	homeHeader     = headerStyle{}
)

// titleSize is the size of the header's title.
func (s headerStyle) titleSize() float32 {
	if s.big {
		return menuTitleSize
	}
	return titleSize
}

// sideMargin is the phone's margin at the sides, as wide as look.Pad.
const sideMargin = 24

// The header's title, and the room kept under it for one more line: how
// tall that line is, and the gap over it. No page has such a line now,
// but the title and what is under it are placed as if it were there.
const titleSize, subtitleSize, titleGap = 32, 20, 8

// menuTitleSize is a menu page's title: it takes the room under it too.
const menuTitleSize = 28 * look.MinorSixth // over a label, 28: 44.4

// headerH is the height of the header panel lying down: a tritone over a
// control, 141.4.
const headerH = control.ControlH * look.Tritone

// avoidHole narrows r so it keeps out of the camera hole, from the side the
// hole is on.
func (c canvas) avoidHole(r rl.Rectangle) rl.Rectangle {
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

// layHeader lays out the top panel in style s; withMode leaves room for the
// direction button in the top right corner, else the stars take that
// corner. Upright, the camera hole sits in the top edge between the two
// corner buttons, and the title has a row below them.
func layHeader(c canvas, s headerStyle, withMode bool) headerLayout {
	h := headerLayout{titleSize: s.titleSize()}
	const small = look.Small
	inner := c.fit(look.Pad)
	rowH := float32(headerH)
	if c.upright() && c.Hole.Width > 0 && c.Hole.Y < rowH {
		// only a hole in the top edge: upside down it sits at the
		// bottom
		rowH = max(rowH, c.Hole.Y+c.Hole.Height+look.Pad)
	}
	h.back = control.Button{
		Rect: rl.NewRectangle(look.Pad, look.Pad, 110,
			rowH-2*look.Pad),
		Label:   "‹",
		Corners: look.Corners{inner, small, small, small},
		OnPanel: true}
	// the stars: in the corner, or left of the direction button
	h.stars = control.Button{
		Rect: rl.NewRectangle(c.W-look.Pad-160, look.Pad, 160,
			rowH-2*look.Pad),
		Corners: look.Corners{small, inner, small, small},
		OnPanel: true}
	h.panel = rl.NewRectangle(0, 0, c.W, rowH)
	if c.upright() {
		// under the buttons: the title and the room under it. The
		// gap under the buttons is pad, and so is the one under that
		h.titleX, h.titleY = sideMargin+28, rowH
		h.panel.Height = rowH + h.titleSize*c.TextScale + titleGap +
			subtitleSize*c.TextScale + look.Pad
		if s.noSubtitle {
			h.panel.Height = rowH + h.titleSize*c.TextScale +
				look.Pad
		}
	} else {
		if withMode {
			h.stars.Rect.X = c.W - look.Pad - 200 - look.Pad - 150
			h.stars.Rect.Width = 150
			h.stars.Corners[1] = small
		}
		h.titleX = h.back.Rect.X + h.back.Rect.Width + look.Pad
		// the title and the room under it, one block, centred in the
		// bar
		h.titleY = (rowH - (titleSize+subtitleSize)*c.TextScale -
			titleGap) / 2
		if s.noSubtitle {
			h.titleY = (rowH - h.titleSize*c.TextScale) / 2
		}
	}
	h.corners = look.Corners{c.Corner, c.Corner, control.PanelRound,
		control.PanelRound}
	return h
}

// layMenuHeader is the header of the pages behind the home screen: the
// lesson lists, the statistics, the settings. They show no stars, so upright
// the title stands in the row, beside the back button, and the bar is lower.
func layMenuHeader(c canvas, s headerStyle) headerLayout {
	h := layHeader(c, s, false)
	h.stars = control.Button{}
	if !c.upright() {
		return h
	}
	b := h.back.Rect
	h.titleX = b.X + b.Width + look.Pad
	h.titleY = b.Y + (b.Height-h.titleSize*c.TextScale)/2
	h.panel.Height = b.Y + b.Height + look.Pad
	return h
}

// fitStars is the star box b fitted to a number numberW wide, with the common
// gap on each side and room for its corner curve; its right edge stays put.
func fitStars(b control.Button, numberW float32) rl.Rectangle {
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
func (c canvas) menuRoom(top float32) rl.Rectangle {
	full := rl.NewRectangle(sideMargin, top, c.W-2*sideMargin,
		c.H-top-sideMargin)
	a := c.avoidHole(full)
	in := max(a.X-full.X, (full.X+full.Width)-(a.X+a.Width))
	return rl.NewRectangle(full.X+in, top, full.Width-2*in, full.Height)
}
