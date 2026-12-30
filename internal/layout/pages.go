package layout

import (
	"math"

	"gehoer/internal/control"
	"gehoer/internal/look"
	"gehoer/internal/notation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the parts of the exercises with a screen of their own stand, and
// the circle of fifths, which stands on several.

// PageStaffW is how long the staff is on the tone ladder and in faste
// forteikn: as the exercise screen's when it is shortest.
const PageStaffW = 440

// MacStaffW is how long the staff is on the Mac, on every screen where no
// circle stands beside it: as the longest question needs, so it has one
// length and one place whatever is asked (the user, 2026-12-30). A shorter
// question's notes stand in the middle of it. The longest is a scale with a
// wrong one beside it, the signs of both written out.
const MacStaffW = 1002

// StaffW is how long the staff of a page of its own is that needs own, and
// Inset how much farther in its notes then stand.
func StaffW(own float32) (length, inset float32) {
	if look.Touch {
		return own, 0
	}
	return MacStaffW, (MacStaffW - own) / 2
}

// StaffLead is how far from the staff's left end the first note stands:
// room for the clef.
const StaffLead = 170

// Circle is the circle of fifths: its room, and its round buttons.
type Circle struct {
	Room rl.Rectangle
	// spots are the places round the circle from the top, C, clockwise:
	// the outer ring, then the inner.
	Spots [2][12]rl.Rectangle
}

// The circle's discs, of its width: the inner a tritone under the
// outer, the interval that halves the octave the circle goes round.
const (
	outerSpot = 0.17
	innerSpot = outerSpot / look.Tritone // 0.1202
)

// layCircle lays the circle out as large as it fits in room.
func layCircle(room rl.Rectangle) Circle {
	c := Circle{Room: room}
	d := min(room.Width, room.Height)
	for ring := range c.Spots {
		// the outer buttons a sixth of the circle wide, the inner ones
		// smaller, as their ring is shorter
		size, r := outerSpot*d, d/2-outerSpot*d/2
		if ring == 1 {
			r -= (outerSpot*d+innerSpot*d)/2 + 0.012*d
			size = innerSpot * d
		}
		for place := range c.Spots[ring] {
			// 0 at the top
			v := float64(place)/12*2*math.Pi - math.Pi/2
			cx := room.X + room.Width/2 + r*float32(math.Cos(v))
			cy := room.Y + room.Height/2 + r*float32(math.Sin(v))
			c.Spots[ring][place] = rl.NewRectangle(cx-size/2,
				cy-size/2, size, size)
		}
	}
	return c
}

// middle is the middle of the circle, and how wide the room inside its
// rings is.
func (c *Circle) Middle() (x, y, width float32) {
	r := c.Room
	d := min(r.Width, r.Height)
	return r.X + r.Width/2, r.Y + r.Height/2,
		d - 2*outerSpot*d - 2*innerSpot*d - 0.04*d
}

// SignatureIn is what the page of key signatures is laid out from.
type SignatureIn struct {
	Canvas
	StaffW float32 // how long the staff is
	// Staff is the staff's room on the Mac, which the exercise's layout
	// gives (Mac); the phone's page places its own.
	Staff rl.Rectangle
}

// Signature places the staff, the circle and the two controls.
type Signature struct {
	Staff        rl.Rectangle
	Circle       Circle
	Replay, Next control.Button
	DockH        float32
	Panels       bool // the controls stand in a dock
}

// LaySignaturePhone lays the page out on a phone: upright, the staff over
// the circle.
func LaySignaturePhone(in SignatureIn) Signature {
	W, H := in.W, in.H
	l := Signature{Panels: true}
	hd := LayHeader(in.Canvas, MenuPageHeader, false)
	top := hd.Bottom() + look.Pad
	l.DockH, l.Replay, l.Next = layDock(in.Canvas)
	bottom := H - l.DockH - look.Pad
	if in.upright() {
		l.Staff = rl.NewRectangle(0, top, W, 0.18*H)
		ct := l.Staff.Y + l.Staff.Height + look.Pad
		l.Circle = layCircle(rl.NewRectangle(sideMargin, ct,
			W-2*sideMargin, bottom-ct))
		return l
	}
	// lying down: the staff on the left, the circle on the right, all the
	// height between header and dock. The staff is zoomed to its height
	// (notation.PlaceStaff): a height that keeps it inside the left half
	block := float32(notation.BlockBottom - notation.BlockTop)
	h := min(bottom-top, (W/2-2*sideMargin)*block/(in.StaffW+40))
	l.Staff = rl.NewRectangle(0, top+(bottom-top-h)/2, W/2, h)
	l.Circle = layCircle(rl.NewRectangle(W/2, top, W/2-sideMargin,
		bottom-top))
	return l
}

// signatureControls is where the controls of the page of key signatures
// stand on the Mac, and signatureFoot how far down the circle reaches.
func signatureControls(h float32) float32 { return h - look.ButtonH - 40 }
func signatureFoot(h float32) float32 {
	return signatureControls(h) - look.Pad
}

// LaySignatureMac lays the page out on the Mac: the staff on the left, the
// circle all the height beside it, from the staff's top to the controls, the
// two placed by the same rule as in the circle's lessons (besideCircle).
func LaySignatureMac(in SignatureIn) Signature {
	var l Signature
	l.Replay, l.Next = layMacControls(in.W, signatureControls(in.H))
	l.Circle = circleBeside(in.Canvas, in.Staff)
	return l
}

// Ladder places the controls of the tone ladder: the two answers in a
// panel and the two controls in a dock, with the band the ladder stands in.
// On a phone they sit on panels; on the Mac they lie on the paper.
type Ladder struct {
	Half, Whole, Replay, Next control.Button
	Answers                   rl.Rectangle
	DockH                     float32
	Top, Bottom               float32
	Panels                    bool
}

// LayLadderPhone lays the tone ladder out on a phone.
func LayLadderPhone(c Canvas) Ladder {
	l := Ladder{Panels: true}
	hd := LayHeader(c, MenuPageHeader, false)
	l.Top = hd.Bottom() + look.Pad
	l.DockH, l.Replay, l.Next = layDock(c)
	h := float32(control.OptionH + 2*look.Pad)
	l.Answers = rl.NewRectangle(sideMargin, c.H-l.DockH-look.Pad-h,
		c.W-2*sideMargin, h)
	ans := control.Row(rl.NewRectangle(l.Answers.X+look.Pad,
		l.Answers.Y+look.Pad, l.Answers.Width-2*look.Pad,
		control.OptionH), 2)
	l.Half = control.Button{Rect: ans[0], Label: "Halvt steg"}
	l.Whole = control.Button{Rect: ans[1], Label: "Heilt steg"}
	l.Bottom = l.Answers.Y - look.Pad
	return l
}

// LayLadderMac lays the tone ladder out on the Mac: the answers in a row, and
// the controls in one under it.
func LayLadderMac(c Canvas) Ladder {
	y := c.H - 2*look.ButtonH - look.ButtonGap - 40
	l := Ladder{Top: 200, Bottom: y - look.Pad}
	left, right := macHalves(c.W, y)
	l.Half = control.Button{Rect: left, Label: "Halvt steg", Key: "1"}
	l.Whole = control.Button{Rect: right, Label: "Heilt steg", Key: "2"}
	l.Replay, l.Next = layMacControls(c.W, y+look.ButtonH+look.ButtonGap)
	return l
}

// layDock places the two controls in the dock of a phone's page, and gives
// the dock's height.
func layDock(c Canvas) (height float32, replay, next control.Button) {
	height = control.ControlH + 2*look.Pad
	row := control.Row(rl.NewRectangle(look.Pad, c.H-height+look.Pad,
		c.W-2*look.Pad, control.ControlH), 2)
	return height, control.Button{Rect: row[0], Label: "Spel om att"},
		control.Button{Rect: row[1], Label: "Neste"}
}

// layMacControls places the same two on the Mac, in a row at y.
func layMacControls(width, y float32) (replay, next control.Button) {
	left, right := macHalves(width, y)
	return control.Button{Rect: left, Label: "Spel om att",
			Key: "mellomrom"},
		control.Button{Rect: right, Label: "Neste", Key: "return"}
}

// macHalves are two buttons sharing a row at y on the Mac.
func macHalves(width, y float32) (left, right rl.Rectangle) {
	w := (width - 3*look.Margin) / 2
	return rl.NewRectangle(look.Margin, y, w, look.ButtonH),
		rl.NewRectangle(2*look.Margin+w, y, w, look.ButtonH)
}

// LayRows are n rows of height h, gap apart, down area: in as many
// columns as it takes to fit them, the columns sharing the width and the
// rows shared evenly among them (6 and 6, not 9 and 3).
func LayRows(area rl.Rectangle, n int, h, gap float32) []rl.Rectangle {
	perCol := max(1, int((area.Height+gap)/(h+gap)))
	cols := (n + perCol - 1) / perCol
	perCol = (n + cols - 1) / cols
	w := (area.Width - float32(cols-1)*gap) / float32(cols)
	rows := make([]rl.Rectangle, n)
	for i := range rows {
		c, k := float32(i/perCol), float32(i%perCol)
		rows[i] = rl.NewRectangle(area.X+c*(w+gap),
			area.Y+k*(h+gap), w, h)
	}
	return rows
}
