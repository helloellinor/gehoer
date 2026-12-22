package game

import (
	"gehoer/internal/look"
	"gehoer/internal/renderer"
	"gehoer/internal/units"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The one way a staff is drawn. Every screen that shows notes calls
// drawStaffBlock for the staff, its camera, barlines and clef, and
// engraveNotes for the notes, so no screen grows a formula of its own.

// staffBlock is where drawStaffBlock put the staff.
type staffBlock struct {
	x, y  float32 // the staff's left end and its bottom line
	clefX float32 // the clef's left edge
	// on a phone: the middle of the block on the canvas, and how much
	// larger it is drawn there
	cx, cy, zoom float32
	done         func() // restore the camera; defer it
}

// staffBlockMid is the middle of the staff block, in its own measures.
const staffBlockMid = float32(staffBlockTop+staffBlockBottom) / 2

// staffBlockAt is where a staff width long stands: on the Mac in the
// staff's room (macStaff), on a phone zoomed to fill area (placeStaff).
func (g *Game) staffBlockAt(width float32, area rl.Rectangle) staffBlock {
	sb := staffBlock{y: 300, zoom: 1}
	if look.Touch {
		// On a phone the staff is drawn larger, as large as fits
		// between the header and the feedback text.
		sb.x = (look.ScreenWidth - width) / 2
		sb.zoom = area.Height / (staffBlockBottom - staffBlockTop)
		sb.cx = area.X + area.Width/2
		sb.cy = area.Y + area.Height/2
	} else {
		st := g.macStaff()
		sb.x, sb.y = st.X, sb.y+st.Y-staffBlockTop
		// a room higher than the block (the circle's lessons): the
		// staff stands in its middle
		block := float32(staffBlockBottom - staffBlockTop)
		sb.y += max(0, (st.Height-block)/2)
	}
	sb.clefX = sb.x + units.StaffSpacesToPixels(0.6)
	return sb
}

// toCanvas is where r, in the block's own measures, lies on the canvas.
func (sb staffBlock) toCanvas(r rl.Rectangle) rl.Rectangle {
	if !look.Touch {
		return r
	}
	return rl.NewRectangle(sb.cx+(r.X-look.ScreenWidth/2)*sb.zoom,
		sb.cy+(r.Y-staffBlockMid)*sb.zoom, r.Width*sb.zoom,
		r.Height*sb.zoom)
}

// drawStaffBlock clears the buffer and draws a staff width long, with
// a barline at both ends and the clef. On a phone the staff block
// (staffBlockTop..Bottom) is zoomed to fill area (see placeStaff).
// line gives each staff line its colour (0 = bottom); nil is all ink.
func (g *Game) drawStaffBlock(width float32, clef string,
	area rl.Rectangle, line func(int) renderer.Color) staffBlock {
	e, buf := g.Engraver, g.Buffer
	buf.Clear()
	sb := g.staffBlockAt(width, area)
	sb.done = func() {}
	if look.Touch {
		scale, offset := look.ViewScale()
		mid := rl.NewVector2(look.ScreenWidth/2, staffBlockMid)
		at := rl.NewVector2(offset.X+sb.cx*scale, offset.Y+sb.cy*scale)
		rl.EndMode2D()
		rl.BeginMode2D(rl.Camera2D{Offset: at, Target: mid,
			Zoom: scale * sb.zoom})
		sb.done = func() {
			rl.EndMode2D()
			rl.BeginMode2D(look.ViewCamera())
		}
	}
	if line == nil {
		line = func(int) renderer.Color { return look.StaffInk }
	}
	e.StaffLines(buf, sb.x, sb.y, width, line)
	e.Barline(buf, sb.x, sb.y, look.StaffInk)
	e.Barline(buf, sb.x+width, sb.y, look.StaffInk)
	e.Clef(buf, clef, sb.clefX, sb.y, look.StaffInk)
	return sb
}

// staffBand is the band from left to right: tall enough for every
// height a note can land on, so its place gives nothing away.
func staffBand(left, right, staffY float32) rl.Rectangle {
	top := staffY - units.StaffSpacesToPixels(4+3.5)
	bottom := staffY + units.StaffSpacesToPixels(3.5)
	return rl.NewRectangle(left, top, right-left, bottom-top)
}

// drawStaffBand draws the band: the grey over what is asked, under
// the notes. Draw it before buf.Execute, so the notes lie on top.
func drawStaffBand(r rl.Rectangle, fill rl.Color) {
	roundness := 2 * look.Small / min(r.Width, r.Height) // as the buttons
	rl.DrawRectangleRounded(r, roundness, 8, fill)
}

// engraveNotes sets the notes: every ledger line first, the lines
// through the heads last in each note's colour, then the heads, so no
// line crosses another note's head (Sak 179).
func (g *Game) engraveNotes(head string, notes []staffNote, y float32) {
	e, buf := g.Engraver, g.Buffer
	for _, through := range []bool{false, true} {
		for _, n := range notes {
			if !n.hidden {
				e.Ledgers(buf, head, n.x, y,
					g.pos(n.t.Diatonic), through, n.color)
			}
		}
	}
	for _, n := range notes {
		if !n.hidden {
			e.Head(buf, head, n.x, y, g.pos(n.t.Diatonic),
				n.accidental(), n.shift, n.color)
		}
	}
}
