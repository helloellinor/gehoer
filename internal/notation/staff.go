package notation

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The one way a staff is drawn. Every screen that shows notes calls
// Engraver.BeginStaff for the staff, its camera, barlines and clef, and
// Engraver.Notes for the notes, so no screen grows a formula of its own.

// The block is the staff with its notes, high and low. It has measures of
// its own, in the pixels of the canvas: from BlockTop to BlockBottom, with
// the staff's bottom line at BlockLine.
const (
	BlockTop, BlockBottom = 156, 364
	BlockLine             = 300
	// BlockMid is the middle of the block.
	BlockMid = float32(BlockTop+BlockBottom) / 2
)

// Staff is where a staff stands. X, Y and ClefX are what notes are set
// by: in the block's own measures on a phone, on the canvas on the Mac.
type Staff struct {
	X, Y  float32 // the staff's left end and its bottom line
	ClefX float32 // the clef's left edge
	// on a phone: the middle of the block on the canvas, and how much
	// larger it is drawn there
	cx, cy, zoom float32
}

// PlaceStaff is where a staff width long stands in room: on the Mac from
// the room's left end, on a phone zoomed to fill the room's height.
func PlaceStaff(width float32, room rl.Rectangle) Staff {
	s := Staff{Y: BlockLine, zoom: 1}
	if look.Touch {
		// On a phone the staff is drawn larger, as large as fits
		// between the header and the feedback text.
		s.X = (look.ScreenWidth - width) / 2
		s.zoom = room.Height / (BlockBottom - BlockTop)
		s.cx = room.X + room.Width/2
		s.cy = room.Y + room.Height/2
	} else {
		s.X, s.Y = room.X, s.Y+room.Y-BlockTop
		// a room higher than the block (the circle's lessons): the
		// staff stands in its middle
		block := float32(BlockBottom - BlockTop)
		s.Y += max(0, (room.Height-block)/2)
	}
	s.ClefX = s.X + StaffSpacesToPixels(0.6)
	return s
}

// ToCanvas is where r, in the block's own measures, lies on the canvas.
func (s Staff) ToCanvas(r rl.Rectangle) rl.Rectangle {
	if !look.Touch {
		return r
	}
	return rl.NewRectangle(s.cx+(r.X-look.ScreenWidth/2)*s.zoom,
		s.cy+(r.Y-BlockMid)*s.zoom, r.Width*s.zoom,
		r.Height*s.zoom)
}

// FromCanvas is where x on the canvas lies in the block's own measures.
func (s Staff) FromCanvas(x float32) float32 {
	if !look.Touch {
		return x
	}
	return look.ScreenWidth/2 + (x-s.cx)/s.zoom
}

// BeginStaff begins a new drawing of a staff: whatever was in the buffer
// is gone, and on a phone the camera is turned to the block, so what the
// caller draws next is in the block's measures. Call End when all is
// drawn, as after raylib's own BeginMode2D.
//
// The staff is width long and stands in room (PlaceStaff), with a barline
// at both ends and the clef. line gives each staff line its colour (0 =
// bottom); nil is all ink.
func (e *Engraver) BeginStaff(buf *CommandBuffer, clef string,
	width float32, room rl.Rectangle, line func(int) rl.Color) Staff {
	buf.Clear()
	s := PlaceStaff(width, room)
	camera := look.ViewCamera()
	if look.Touch {
		scale, offset := look.ViewScale()
		mid := rl.NewVector2(look.ScreenWidth/2, BlockMid)
		at := rl.NewVector2(offset.X+s.cx*scale, offset.Y+s.cy*scale)
		camera = rl.Camera2D{Offset: at, Target: mid,
			Zoom: scale * s.zoom}
		rl.EndMode2D()
		rl.BeginMode2D(camera)
	}
	buf.pixels = PixelsUnder(camera)
	if line == nil {
		line = func(int) rl.Color { return look.StaffInk }
	}
	e.StaffLines(buf, s.X, s.Y, width, line)
	e.Barline(buf, s.X, s.Y, look.StaffInk)
	e.Barline(buf, s.X+width, s.Y, look.StaffInk)
	e.Clef(buf, clef, s.ClefX, s.Y, look.StaffInk)
	return s
}

// End turns the camera back to the whole canvas, after BeginStaff.
func (s Staff) End() {
	if look.Touch {
		rl.EndMode2D()
		rl.BeginMode2D(look.ViewCamera())
	}
}

// Signature writes a key signature from x: the same accidental ("sharp"
// or "flat") at each staff position in at, from left to right. down is
// how many positions lower they all stand: 2 in the F clef, when at is
// for the G clef.
func (e *Engraver) Signature(buf *CommandBuffer, accidental string,
	at []int, down int, x, y float32, ink rl.Color) {
	name := accidentalGlyph(accidental)
	step := e.GlyphWidth(name) + StaffSpacesToPixels(0.2)
	for i, pos := range at {
		e.Glyph(buf, name, x+float32(i)*step, PosY(y, pos-down), ink)
	}
}
