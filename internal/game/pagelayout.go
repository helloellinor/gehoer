package game

import (
	"math"

	"gehoer/internal/control"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the parts of the exercises with a screen of their own stand, and
// the circle of fifths, which stands on several. Pure, as phonelayout.go is.

// circleLayout is the circle of fifths: its room, and its round buttons.
type circleLayout struct {
	room rl.Rectangle
	// spots are the places round the circle from the top, C, clockwise:
	// the outer ring, then the inner.
	spots [2][12]rl.Rectangle
}

// The circle's discs, of its width: the inner a tritone under the
// outer, the interval that halves the octave the circle goes round.
const (
	outerSpot = 0.17
	innerSpot = outerSpot / look.Tritone // 0.1202
)

// layCircle lays the circle out as large as it fits in room.
func layCircle(room rl.Rectangle) circleLayout {
	c := circleLayout{room: room}
	d := min(room.Width, room.Height)
	for ring := range c.spots {
		// the outer buttons a sixth of the circle wide, the inner ones
		// smaller, as their ring is shorter
		size, r := outerSpot*d, d/2-outerSpot*d/2
		if ring == 1 {
			r -= (outerSpot*d+innerSpot*d)/2 + 0.012*d
			size = innerSpot * d
		}
		for place := range c.spots[ring] {
			// 0 at the top
			v := float64(place)/12*2*math.Pi - math.Pi/2
			cx := room.X + room.Width/2 + r*float32(math.Cos(v))
			cy := room.Y + room.Height/2 + r*float32(math.Sin(v))
			c.spots[ring][place] = rl.NewRectangle(cx-size/2,
				cy-size/2, size, size)
		}
	}
	return c
}

// middle is the middle of the circle, and how wide the room inside its
// rings is.
func (c *circleLayout) middle() (x, y, width float32) {
	r := c.room
	d := min(r.Width, r.Height)
	return r.X + r.Width/2, r.Y + r.Height/2,
		d - 2*outerSpot*d - 2*innerSpot*d - 0.04*d
}

// signatureIn is what the page of key signatures is laid out from.
type signatureIn struct {
	canvas
	StaffW float32 // how long the staff is
	// Staff is the staff's room on the Mac, which the exercise's layout
	// gives (macLayout); the phone's page places its own.
	Staff rl.Rectangle
}

// signatureLayout places the staff, the circle and the two controls.
type signatureLayout struct {
	staff        rl.Rectangle
	circle       circleLayout
	replay, next control.Button
	dockH        float32
	panels       bool // the controls stand in a dock
}

// laySignaturePhone lays the page out on a phone: upright, the staff over
// the circle.
func laySignaturePhone(in signatureIn) signatureLayout {
	W, H := in.W, in.H
	l := signatureLayout{panels: true}
	hd := layHeader(in.canvas, menuPageHeader, false)
	top := hd.bottom() + look.Pad
	l.dockH, l.replay, l.next = layDock(in.canvas)
	bottom := H - l.dockH - look.Pad
	if in.upright() {
		l.staff = rl.NewRectangle(0, top, W, 0.18*H)
		ct := l.staff.Y + l.staff.Height + look.Pad
		l.circle = layCircle(rl.NewRectangle(sideMargin, ct,
			W-2*sideMargin, bottom-ct))
		return l
	}
	// lying down: the staff on the left, the circle on the right, all the
	// height between header and dock. The staff is zoomed to its height
	// (drawStaffBlock): a height that keeps it inside the left half
	block := float32(staffBlockBottom - staffBlockTop)
	h := min(bottom-top, (W/2-2*sideMargin)*block/(in.StaffW+40))
	l.staff = rl.NewRectangle(0, top+(bottom-top-h)/2, W/2, h)
	l.circle = layCircle(rl.NewRectangle(W/2, top, W/2-sideMargin,
		bottom-top))
	return l
}

// laySignatureMac lays the page out on the Mac: the staff on the left, the
// circle all the height beside it, from the staff's top to the controls, so
// the two never meet, whatever the window's size.
func laySignatureMac(in signatureIn) signatureLayout {
	var l signatureLayout
	y := in.H - look.ButtonH - 40
	l.replay, l.next = layMacControls(in.W, y)
	x := in.Staff.X + in.Staff.Width + look.Margin
	l.circle = layCircle(rl.NewRectangle(x, in.Staff.Y,
		in.W-look.Margin-x, y-look.Pad-in.Staff.Y))
	return l
}

// stepLayout places the controls of the tone ladder: the two answers in a
// panel and the two controls in a dock, with the band the ladder stands in.
// On a phone they sit on panels; on the Mac they lie on the paper.
type stepLayout struct {
	half, whole, replay, next control.Button
	ansPanel                  rl.Rectangle
	dockH                     float32
	top, bottom               float32
	panels                    bool
}

// layStepPhone lays the tone ladder out on a phone.
func layStepPhone(c canvas) stepLayout {
	l := stepLayout{panels: true}
	hd := layHeader(c, menuPageHeader, false)
	l.top = hd.bottom() + look.Pad
	l.dockH, l.replay, l.next = layDock(c)
	h := float32(control.OptionH + 2*look.Pad)
	l.ansPanel = rl.NewRectangle(sideMargin, c.H-l.dockH-look.Pad-h,
		c.W-2*sideMargin, h)
	ans := control.Row(rl.NewRectangle(l.ansPanel.X+look.Pad,
		l.ansPanel.Y+look.Pad, l.ansPanel.Width-2*look.Pad,
		control.OptionH), 2)
	l.half = control.Button{Rect: ans[0], Label: "Halvt steg"}
	l.whole = control.Button{Rect: ans[1], Label: "Heilt steg"}
	l.bottom = l.ansPanel.Y - look.Pad
	return l
}

// layStepMac lays the tone ladder out on the Mac: the answers in a row, and
// the controls in one under it.
func layStepMac(c canvas) stepLayout {
	y := c.H - 2*look.ButtonH - look.ButtonGap - 40
	l := stepLayout{top: 200, bottom: y - look.Pad}
	left, right := macHalves(c.W, y)
	l.half = control.Button{Rect: left, Label: "Halvt steg", Key: "1"}
	l.whole = control.Button{Rect: right, Label: "Heilt steg", Key: "2"}
	l.replay, l.next = layMacControls(c.W, y+look.ButtonH+look.ButtonGap)
	return l
}

// layDock places the two controls in the dock of a phone's page, and gives
// the dock's height.
func layDock(c canvas) (height float32, replay, next control.Button) {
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

// layAnswerRows are n rows of height h, gap apart, down area: in as many
// columns as it takes to fit them, the columns sharing the width and the
// rows shared evenly among them (6 and 6, not 9 and 3).
func layAnswerRows(area rl.Rectangle, n int, h, gap float32) []rl.Rectangle {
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
