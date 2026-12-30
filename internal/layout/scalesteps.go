package layout

import (
	"gehoer/internal/control"
	"gehoer/internal/look"
	"gehoer/internal/piano"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the parts of neste steg stand: a staff as wide as the screen has
// room for, and the exercise screen's own piano and controls under it.

// ScaleStepsIn is what the page is laid out from.
type ScaleStepsIn struct {
	Canvas
	StaffW float32 // how long the staff is
	Title  float32 // the Mac: where the title's line begins
	Board  piano.Board
}

// ScaleSteps places the staff, the piano and the two controls.
type ScaleSteps struct {
	Staff        rl.Rectangle
	PianoView    rl.Rectangle // where the 3D piano is drawn
	Replay, Next control.Button
	Dock         rl.Rectangle // the phone's; empty on the Mac
	DockCorners  look.Corners
}

// LayScaleStepsPhone lays the page out on a phone, either way it is held.
func LayScaleStepsPhone(in ScaleStepsIn) ScaleSteps {
	p := LayPhone(PhoneIn{Canvas: in.Canvas, StaffW: in.StaffW,
		PianoRoom: look.Pad})
	if in.upright() {
		p.setBoard(in.Board, in.Scale)
	}
	hd := LayMenuHeader(in.Canvas, MenuPageHeader)
	top := hd.Bottom() + look.Pad
	room := in.avoidHole(rl.NewRectangle(sideMargin, top,
		in.W-2*sideMargin, p.PianoTop-look.Pad-top))
	return ScaleSteps{Staff: LayStaff(room, in.StaffW),
		PianoView: p.PianoView, Replay: p.Replay, Next: p.Next,
		Dock: p.Dock, DockCorners: p.DockCorners}
}

// setBoard puts another board in the dock of an upright screen, its front
// where the piano's was. The dock grows or shrinks with it, upwards.
func (l *Phone) setBoard(b piano.Board, scale float32) {
	r := l.Piano
	bottom := r.Y + r.Height
	l.PianoView = b.Between(r.X, r.Width, r.Y, bottom, scale)
	d := b.Drawn(l.PianoView)
	l.PianoView.Y += bottom - (d.Y + d.Height)
	higher := d.Height - r.Height
	l.Piano = rl.NewRectangle(r.X, r.Y-higher, r.Width, d.Height)
	l.PianoTop = l.Piano.Y
	l.Dock.Y -= higher
	l.Dock.Height += higher
}

// LayScaleStepsMac lays the page out on the Mac. There are no answers to
// press but the keys, so the piano is larger than the exercise's.
func LayScaleStepsMac(in ScaleStepsIn) ScaleSteps {
	const pianoRoom, pianoH, breadth = 24, 260, 0.95
	m := LayMac(MacIn{Canvas: in.Canvas, StaffW: in.StaffW, Page: true,
		Title: in.Title, PianoRoom: pianoRoom, PianoH: pianoH,
		PianoBreadth: breadth})
	return ScaleSteps{Staff: m.Staff, PianoView: m.PianoView,
		Replay: control.Button{Rect: m.Replay, Label: "Spel om att",
			Key: "mellomrom"},
		Next: control.Button{Rect: m.Next, Label: "Neste",
			Key: "return"}}
}
