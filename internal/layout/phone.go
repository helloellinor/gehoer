// Package layout works out where each part of a screen stands.
//
// The functions here are pure: numbers in, rectangles out. All they need to
// know is handed to them, so the same numbers always give the same places,
// and the places need working out again only when a number is another; Kept
// sees to that. Nothing here draws, or asks what the player is doing: the
// screens gather the numbers (game's view.go and mac.go) and draw what they
// get back.
package layout

import (
	"math"

	"gehoer/internal/control"
	"gehoer/internal/look"
	"gehoer/internal/notation"
	"gehoer/internal/piano"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the parts of the phone's exercise screen stand.

// Canvas is what there is to draw on, and what the phone's glass takes of
// it.
type Canvas struct {
	W, H float32 // the canvas (look.ScreenWidth, look.ScreenHeight)
	// Scale is how many pixels a canvas unit is.
	Scale float32
	// TextScale is how much larger words are set (look.TextScale).
	TextScale float32
	// Corner is the radius of the screen's own corners, on the canvas.
	Corner float32
	// Hole is the camera hole with a gap round it; empty where there
	// is none.
	Hole rl.Rectangle
}

// upright tells whether the canvas is taller than it is wide.
func (c Canvas) upright() bool { return c.H > c.W }

// fit is the corner radius of a shape pad inside a corner of the screen:
// it runs alongside the screen's own.
func (c Canvas) fit(pad float32) float32 {
	return max(12, c.Corner-look.Edge-pad)
}

// PhoneIn is all that the phone's exercise screen is laid out from. Every
// field can be compared, so two of them can be, with ==: the layout is
// kept for as long as this stays the same.
type PhoneIn struct {
	Canvas
	Choices int  // how many answers there are
	Free    bool // free practice: there is a button for the direction
	Circle  bool // the answers stand on the circle of fifths
	// StaffW is how long the staff is, in the staff's own units.
	StaffW float32
	// PianoRoom is how much lower the piano stands lying down, to keep
	// clear of the band over the hidden notes.
	PianoRoom float32
}

// Phone places the parts of the exercise screen. Panels run out to the
// screen edges: a header along the top with the back button and the stars in
// its two corners, and a dock along the bottom with the piano and the
// controls. Their outer corners are the screen's own; the buttons in the
// corners follow the same curve one gap inside. Nothing is placed under the
// camera hole. Lying down, staff and answers share the band between the
// panels side by side; upright, they stack.
type Phone struct {
	Head  Header
	Staff rl.Rectangle
	// staffSnap is added to the staff's length, in its own units, so
	// its end sits on a key's line.
	StaffSnap            float32
	FeedbackX, FeedbackY float32
	Panel, Answers       rl.Rectangle
	Choices              []rl.Rectangle // each answer, on the panel
	Circle               Circle         // in the circle's lessons
	Feed                 rl.Rectangle   // the feedback container
	AnswerCols           int
	Dock                 rl.Rectangle
	DockCorners          look.Corners
	Replay, Next, Mode   control.Button
	Piano                rl.Rectangle
	PianoTop             float32 // where the piano's back is
	// pianoView is where the 3D piano is drawn: over the dock and
	// past it.
	PianoView rl.Rectangle
}

// LayPhone works out where everything stands.
func LayPhone(in PhoneIn) Phone {
	var l Phone
	l.Head = LayHeader(in.Canvas, ExerciseHeader, in.Free)
	outer := in.Corner
	l.DockCorners = look.Corners{control.PanelRound, control.PanelRound,
		outer, outer}
	if in.upright() {
		l.upright(in)
	} else {
		l.lying(in)
	}
	// the feedback over the staff; the answers have the whole panel
	l.FeedbackX = l.Feed.X + l.Feed.Width/2
	l.FeedbackY = l.Feed.Y + look.Pad
	l.Answers = rl.NewRectangle(l.Panel.X+look.Pad, l.Panel.Y+look.Pad,
		l.Panel.Width-2*look.Pad, l.Panel.Height-2*look.Pad)
	l.Choices = layChoices(l.Answers, in.Choices, l.AnswerCols)
	if in.Circle {
		room := l.Answers
		if !in.upright() {
			// lying down height is scarce: all of the panel but a
			// rim
			p := l.Panel
			const rim = look.Pad / 2
			room = rl.NewRectangle(p.X+rim, p.Y+rim,
				p.Width-2*rim, p.Height-2*rim)
		}
		l.Circle = layCircle(room)
	}
	return l
}

// lying places the parts with the phone lying down: the staff on the left,
// the answers on the right, and the piano in the dock between the controls.
//
// The piano stands well back, over the dock's top edge. The answer panel
// stands as far from every grey surface round it as from the others: the
// header, the staff's lines, the phone's side and the dock. The piano is
// not measured from: it fits in under the panel, a little room below it.
func (l *Phone) lying(in PhoneIn) {
	W, H, inner := in.W, in.H, in.fit(look.Pad)
	const dockH, col = 260, 210
	const s = look.Small
	l.Dock = rl.NewRectangle(0, H-dockH, W, dockH)
	y, h := l.Dock.Y+look.Pad, float32(dockH-2*look.Pad)
	l.Replay = control.Button{Rect: rl.NewRectangle(look.Pad, y, col, h),
		Label:   "Spel om att",
		Corners: look.Corners{s, s, s, inner}, OnPanel: true}
	l.Next = control.Button{
		Rect:    rl.NewRectangle(W-look.Pad-col, y, col, h),
		Label:   "Neste",
		Corners: look.Corners{s, s, inner, s}, OnPanel: true}
	l.Mode = control.Button{
		Rect: rl.NewRectangle(W-look.Pad-200, look.Pad, 200,
			headerH-2*look.Pad),
		Corners: look.Corners{s, inner, s, s}, OnPanel: true}
	px := l.Replay.Rect.X + col + look.Pad
	l.Piano = rl.NewRectangle(px, y, l.Next.Rect.X-look.Pad-px, h)

	top, bottom := l.Head.Bottom()+look.Pad, l.Dock.Y-look.Pad
	l.PianoTop = bottom
	// the staff's column is only as wide as the staff at full height;
	// the right column gets the rest
	half := (W - 2*sideMargin - look.Pad) / 2
	zoom := min(2.2, (bottom-top)/(notation.BlockBottom-notation.BlockTop))
	left := min(half, (in.StaffW+40)*zoom)
	right := W - 2*sideMargin - look.Pad - left
	// the staff's column keeps a little room each side of its lines
	// (about 17 at the staff's scale beyond its lines); the panel
	// reaches into that on its side, so it stands as far from the
	// lines' end as it does from the header
	reach := 17 * zoom
	l.Panel = in.avoidHole(rl.NewRectangle(W-sideMargin-right-reach, top,
		right+reach, bottom-top))
	// height is scarce: the staff keeps all of its column, and the
	// feedback lines lie over the top of it, on the stave
	column := in.avoidHole(rl.NewRectangle(sideMargin, top, left,
		bottom-top))
	l.Staff = LayStaff(column, in.StaffW)
	l.Feed = rl.NewRectangle(column.X, column.Y-look.Pad/2, column.Width,
		feedH(in.TextScale))
	// many answers lie in two wide rows, so each stays tall enough to
	// tap; where they then were too narrow for their names, four to a
	// row, or three
	wide := func(cols int) float32 {
		gaps := float32(2*look.Pad + (cols-1)*look.Pad)
		return (l.Panel.Width - gaps) / float32(cols)
	}
	l.AnswerCols = 4
	if n := in.Choices; n > 8 {
		if wide((n+1)/2) >= narrowestAnswer {
			l.AnswerCols = (n + 1) / 2
		} else if wide(4) < roomyAnswer {
			l.AnswerCols = 3
		}
	}
	// a little lower and so a little smaller: room between the piano's
	// rail and the band over the hidden notes, which turns gold. The
	// drawn front edge lines up with the bottom of the buttons
	l.PianoView = piano.ViewTo(l.Piano.X, l.Piano.Width,
		l.PianoTop+in.PianoRoom, l.Piano.Y+l.Piano.Height, in.Scale)
	l.snapStaffEnd(in.StaffW)
}

// upright places the parts with the phone held upright, one over the other:
// the staff, the answers, and the dock. The piano is on top in the dock,
// the drawn case filling its room rail to wood, so no gap stands over it;
// the controls under it along the bottom of the screen, where the thumbs
// are, their outer corners running along the screen's.
func (l *Phone) upright(in PhoneIn) {
	W, H := in.W, in.H
	const ctrlH = 100
	pianoH := min(440, H*0.26)
	// over the piano, room for the gold frame of the bonus round as well
	// (drawBonusFrame), so it stands a whole gap below the answers
	top := float32(look.Pad + bonusFrameRoom)
	dockH := top + pianoH + look.Pad + ctrlH + look.Pad
	l.Dock = rl.NewRectangle(0, H-dockH, W, dockH)
	y := H - look.Pad - ctrlH
	row := func(x, w float32) rl.Rectangle {
		return rl.NewRectangle(x, y, w, ctrlH)
	}
	w := (W - 4*look.Pad) / 3
	l.Replay = control.Button{Rect: row(look.Pad, w),
		Label: "Spel om att", OnPanel: true}
	l.Mode = control.Button{Rect: row(look.Pad+w+look.Pad, w),
		OnPanel: true}
	l.Next = control.Button{Rect: row(look.Pad+2*(w+look.Pad), w),
		Label: "Neste", OnPanel: true}
	if !in.Free {
		// no button for the direction: the two share the row, with no
		// hole in the middle
		w2 := (W - 3*look.Pad) / 2
		l.Replay.Rect.Width = w2
		l.Next.Rect = row(look.Pad+w2+look.Pad, w2)
	}
	for _, b := range []*control.Button{&l.Replay, &l.Mode, &l.Next} {
		b.Corners = look.CornersIn(b.Rect, look.Small, in.Corner,
			W, H)
	}
	l.Piano = rl.NewRectangle(look.Pad, l.Dock.Y+top, W-2*look.Pad, pianoH)
	l.PianoView = piano.Between(l.Piano.X, l.Piano.Width, l.Piano.Y,
		l.Piano.Y+l.Piano.Height, in.Scale)
	// the width may hold the drawn piano lower than its room: the dock
	// shrinks to it, so it stands a gap from the controls as from the top
	d := piano.Drawn(l.PianoView)
	if d.Height > 0 && d.Height < l.Piano.Height {
		short := l.Piano.Height - d.Height
		l.Dock.Y += short
		l.Dock.Height -= short
		l.Piano = rl.NewRectangle(l.Piano.X, l.Piano.Y+short,
			l.Piano.Width, d.Height)
		// the drawn rail on the room's top
		l.PianoView.Y += l.Piano.Y - d.Y
	}
	l.PianoTop = l.Piano.Y

	// the answers on a panel of their own; above it the feedback, as
	// lines on the paper with no box (as asked, 2026-12-07)
	l.AnswerCols = 3
	headerBottom := l.Head.Bottom() + look.Pad
	rows := float32((max(1, in.Choices) + 2) / 3)
	ph := look.Pad + rows*72 + (rows-1)*look.Pad + look.Pad
	if in.Circle {
		// the circle is the panel: as tall as it is wide, when
		// the staff still has room for its one note above it
		room := l.Dock.Y - look.Pad - headerBottom - look.Pad
		ph = min(W-2*sideMargin, room-300)
	}
	l.Panel = rl.NewRectangle(sideMargin, l.Dock.Y-look.Pad-ph,
		W-2*sideMargin, ph)
	// the staff has all the room above the answers; there are no written
	// lines (only listening names what it plays, over the top of it)
	l.Staff = LayStaff(rl.NewRectangle(sideMargin, headerBottom,
		W-2*sideMargin, l.Panel.Y-look.Pad-headerBottom), in.StaffW)
	l.Feed = rl.NewRectangle(sideMargin, headerBottom-look.Pad/2,
		W-2*sideMargin, feedH(in.TextScale))
}

// snapStaffEnd moves the staff's right end a little, onto the nearest line
// between two keys drawn on up towards the piano's vanishing point, so the
// staff seems cast up from the keys. The left end, with the clef, stays.
func (l *Phone) snapStaffEnd(width float32) {
	v := l.PianoView
	if v.Width <= 0 || v.Height <= 0 || l.Staff.Height <= 0 {
		return
	}
	zoom := l.Staff.Height / (notation.BlockBottom - notation.BlockTop)
	endX := l.Staff.X + l.Staff.Width/2 + width/2*zoom
	// the staff's middle line, on the canvas
	y := l.Staff.Y + l.Staff.Height/2 +
		(notation.BlockLine-notation.StaffSpacesToPixels(2)-
			notation.BlockMid)*zoom
	const H = 1000
	aspect := v.Width / v.Height
	W := int32(H * aspect)
	cam := piano.Camera(aspect)
	at := func(x, z float32) rl.Vector2 {
		p := rl.GetWorldToScreenEx(rl.NewVector3(x, piano.KeyH, z),
			cam, W, H)
		return rl.NewVector2(v.X+p.X/float32(W)*v.Width,
			v.Y+p.Y/H*v.Height)
	}
	best := float32(math.MaxFloat32)
	for i := 0; i <= piano.Whites(piano.Octaves(aspect)); i++ {
		a, b := at(float32(i), -piano.KeyLen), at(float32(i), 0)
		if b.Y == a.Y {
			continue
		}
		x := a.X + (b.X-a.X)*(y-a.Y)/(b.Y-a.Y)
		if x > l.Panel.X-staffClear {
			continue // up against the answers' panel, or under it
		}
		if math.Abs(float64(x-endX)) < math.Abs(float64(best)) {
			best = x - endX
		}
	}
	if math.Abs(float64(best)) > 200 {
		return // no line near
	}
	l.StaffSnap = best / zoom
	l.Staff.X += best / 2 // the staff is drawn centred: the left end stays
}

// The gold frame of the bonus round: its gap round the piano, its line, and
// the room the two take beside it, which is kept free over the piano.
const (
	BonusFrameGap   = look.Pad / 2
	BonusFrameThick = 6
	bonusFrameRoom  = BonusFrameGap + BonusFrameThick
)

// LayStaff centres a staff of the given length in area, as large as it
// fits there.
func LayStaff(area rl.Rectangle, length float32) rl.Rectangle {
	const block = notation.BlockBottom - notation.BlockTop
	zoom := min(2.2, area.Height/block, area.Width/(length+40))
	h := zoom * block
	return rl.NewRectangle(area.X, area.Y+(area.Height-h)/2, area.Width, h)
}

// The width a button needs for the name of an interval, «vesle sekund»:
// narrowestAnswer in the smallest size a button is written in, 12, and
// roomyAnswer in size 15.
const narrowestAnswer, roomyAnswer = 112, 139

// staffClear is the least room between the staff's last line and the
// answers' panel.
const staffClear = look.Small / 2

// the feedback's text sizes and the space between its two lines
const feedSize, lineSize, lineGap = 26, 20, 8

// feedH is the height of the feedback container: two lines of text with the
// common gap above and below.
func feedH(textScale float32) float32 {
	return 2*look.Pad + (feedSize+lineSize)*textScale + lineGap
}

// layChoices lays n answers out in cols columns on area, filling it; a last
// row with fewer stands in the middle.
func layChoices(area rl.Rectangle, n, cols int) []rl.Rectangle {
	rows := (n + cols - 1) / cols
	const gap = look.Pad
	h := min(96, (area.Height-float32(rows-1)*gap)/float32(rows))
	top := area.Y +
		(area.Height-(float32(rows)*h+float32(rows-1)*gap))/2
	w := (area.Width - float32(cols-1)*gap) / float32(cols)
	out := make([]rl.Rectangle, n)
	for i := range out {
		row := i / cols
		inRow := cols
		if row == rows-1 {
			inRow = n - row*cols
		}
		full := float32(inRow)*w + float32(inRow-1)*gap
		left := area.X + (area.Width-full)/2
		out[i] = rl.NewRectangle(left+float32(i%cols)*(w+gap),
			top+float32(row)*(h+gap), w, h)
	}
	return out
}
