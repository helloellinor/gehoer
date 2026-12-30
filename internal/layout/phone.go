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
	// Widest is how wide the widest answer's name is at size 24, twice
	// the smallest a button is written in.
	Widest float32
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
	// StaffSnap is added to the staff's length lying down, in its own
	// units, so its end sits on a key's line.
	StaffSnap float32
	// Praise is the room for the words that flash (words.go).
	Praise               PraiseRoom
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
	// pad is the air over and under the answers on their panel, and gap
	// that between their rows; to the sides both are look.Pad.
	pad, gap float32
}

// LayPhone works out where everything stands.
func LayPhone(in PhoneIn) Phone {
	var l Phone
	l.Head = LayHeader(in.Canvas, ExerciseHeader, in.Free)
	outer := in.Corner
	l.DockCorners = look.Corners{control.PanelRound, control.PanelRound,
		outer, outer}
	tallest := float32(uprightRow)
	if in.upright() {
		l.upright(in)
	} else {
		l.lying(in)
		tallest = 96
	}
	// the feedback over the staff; the answers have the whole panel
	l.FeedbackX = l.Feed.X + l.Feed.Width/2
	l.FeedbackY = l.Feed.Y + look.Pad
	l.Answers = rl.NewRectangle(l.Panel.X+look.Pad, l.Panel.Y+l.pad,
		l.Panel.Width-2*look.Pad, l.Panel.Height-2*l.pad)
	l.Choices = layChoices(l.Answers, in.Choices, l.AnswerCols, l.gap,
		tallest)
	if in.Circle {
		// height is scarce: all of the panel but a rim
		l.Circle = layCircle(inset(l.Panel, look.Pad/2))
	}
	return l
}

// inset is r with a rim taken off all round.
func inset(r rl.Rectangle, rim float32) rl.Rectangle {
	return rl.NewRectangle(r.X+rim, r.Y+rim, r.Width-2*rim,
		r.Height-2*rim)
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
	l.pad, l.gap = look.Pad, look.Pad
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
	least := float32(leastTap)
	if l.Head.TwoRows && in.Choices > 8 {
		// a tablet: the title's row has taken of the height
		l.pad, l.gap = look.Small, look.Small
		least = tabletRow
	}
	tall := func(cols int) float32 {
		rows := float32((in.Choices + cols - 1) / cols)
		return (l.Panel.Height - 2*l.pad - (rows-1)*l.gap) / rows
	}
	if n := in.Choices; n > 8 {
		if wide((n+1)/2) >= narrowestAnswer {
			l.AnswerCols = (n + 1) / 2
		} else if wide(4) < roomyAnswer && tall(3) >= least {
			l.AnswerCols = 3
		}
	}
	// where the widest name still would not go in, fewer to a row, as
	// long as the rows stay tall enough
	for l.AnswerCols > 1 && wide(l.AnswerCols) < in.Widest/2+20 &&
		tall(l.AnswerCols-1) >= least {
		l.AnswerCols--
	}
	// a little lower and so a little smaller: room between the piano's
	// rail and the band over the hidden notes, which turns gold. The
	// drawn front edge lines up with the bottom of the buttons
	l.PianoView = piano.ViewTo(l.Piano.X, l.Piano.Width,
		l.PianoTop+in.PianoRoom, l.Piano.Y+l.Piano.Height, in.Scale)
	// the words have one place, whatever is asked
	most := LayStaff(in.avoidHole(rl.NewRectangle(sideMargin, top,
		min(half, (in.wordsStaff()+40)*zoom), bottom-top)),
		in.wordsStaff())
	foot := min(overPiano(l.PianoView), l.Dock.Y)
	lift := in.liftForWords(most, foot)
	most.Y, l.Staff.Y = most.Y-lift, l.Staff.Y-lift
	l.snapStaffEnd(in.StaffW)
	l.wordsUnder(in, most, foot)
}

// The parts of the upright screen. What stands on it has one place on a
// given screen, whatever is asked (the user, 2026-12-25: it was tiresome
// that the staff moved as more buttons came). So there is always room for
// the most answers there can be. The answers keep one size too, and their
// panel is as tall as its rows, up from the dock: with fewer, the room over
// it is empty. Only a staff longer than most, a scale's, is drawn smaller,
// about the same middle.
const (
	// mostRows is how many rows the most answers take, twelve, three to
	// a row; on a tablet they stand four to a row, in mostRowsTablet.
	mostRows, mostRowsTablet = 4, 3
	// uprightRow is how tall an answer is upright; lower only where the
	// rows there are have no room for it.
	uprightRow = 72
	// tabletShape: a canvas lower than this, for its width, is a
	// tablet's. All on it is twice as large to the hand, so an answer
	// may be as low as tabletRow.
	tabletShape = 1.4
	tabletRow   = 44
)

// fitting is one way to share the height of an upright screen.
type fitting struct {
	praise   float32 // the size of the praise
	lines    int     // and how many lines it has room for
	clear    float32 // over the praise's room and under it
	air      float32 // between the other parts
	controls float32 // how tall the control buttons are
	pad, gap float32 // over and under the answers, and between rows
	row      float32 // the least height of an answer
	// over is how far the praise's room may reach down over the staff's
	// own, in the staff's units: at most overClef.
	over float32
	// staff is how much of its full size the staff must have, if this is
	// to be used.
	staff float32
}

// overClef is the room at the top of the staff's own where only the notes
// on ledger lines come: over the clef, which reaches a space and a half
// over the lines, as the band reaches three and a half.
const overClef = 40

// circleOver is the room the header, the staff with the circle's one note
// and the air round them take: the circle has the rest.
const circleOver = 372

// fittings are the ways there are, the roomiest first: the first that
// leaves the staff large enough is used. The staff keeps its size as long
// as it can (the user, 2026-12-26: smaller, it was too small). First the
// praise has one line, then it is smaller and stands right over the clef,
// and the air and the answers give way; on the lowest screens, as an iPhone
// 8's with the browser's bars showing, the controls and the staff too.
var fittings = [...]fitting{
	{praise: PraiseSize, lines: 2, clear: look.Small, air: look.Pad,
		controls: control.ControlH, pad: look.Pad, gap: look.Pad,
		row: 72, staff: 1},
	{praise: PraiseSize, lines: 1, clear: look.Small, air: look.Pad,
		controls: control.ControlH, pad: look.Pad, gap: look.Pad,
		row: 72, staff: 1},
	{praise: 32, lines: 1, clear: look.Small, air: look.Pad,
		controls: control.ControlH, pad: look.Pad, gap: look.Small,
		row: 56, over: overClef, staff: 0.85},
	// the clock runs along the foot of the panel, 12 high: the air under
	// the answers is a little more than that
	{praise: 32, lines: 1, clear: look.Small / 2, air: look.Small,
		controls: 72, pad: 18, gap: look.Small, row: 52,
		over: overClef},
}

// upright places the parts with the phone held upright, one over the other:
// the praise, the staff, the answers, and the dock.
func (l *Phone) upright(in PhoneIn) {
	rows, leastRow := float32(mostRows), float32(0)
	l.AnswerCols = 3
	if in.H < tabletShape*in.W {
		rows, leastRow = mostRowsTablet, tabletRow
		if in.Choices > 6 && in.Choices != 9 {
			l.AnswerCols = 4
		}
	}
	width := in.W - 2*sideMargin
	// all the ink a staff can have: the band is as tall as notes stand
	band := notation.BandRect(0, 1, notation.BlockLine)
	full := uprightZoom(width, PageStaffW)

	var zoom, inkH, panelH, left float32
	var f fitting
	for _, f = range fittings {
		l.dock(in, f.controls)
		// what is left for the staff when the rest has the least it
		// can do with
		left = l.Dock.Y - l.Head.Bottom() - 2*f.clear - 2*f.air -
			praiseH(f.praise, f.lines, in.TextScale)
		row := f.row
		if leastRow > 0 {
			row = leastRow
		}
		panelH = 2*f.pad + rows*row + (rows-1)*f.gap
		if in.Circle {
			// the circle is as tall as it is wide, when the staff
			// still has room for its one note above it
			panelH = min(width, l.Dock.Y-l.Head.Bottom()-circleOver)
		}
		// a window lower than any phone's: the answers are pressed
		// together before the staff is gone
		inkH = band.Height - f.over
		zoom = max(0.3, min(full, (left-panelH)/inkH))
		if zoom >= f.staff*full {
			break
		}
	}
	// what is over goes to the answers, till they have their full height,
	// and then to the air over the praise and under the staff
	tall := func(rows, row float32) float32 {
		return 2*f.pad + rows*row + (rows-1)*f.gap
	}
	if !in.Circle {
		panelH = tall(rows, uprightRow)
	}
	panelH = min(panelH, left-zoom*inkH)
	if in.Circle && panelH < leastCircle {
		l.circleBeside(in)
		return
	}
	spare := left - zoom*inkH - panelH
	mostH := panelH // with the most answers there can be
	if !in.Circle {
		used := (max(1, in.Choices) + l.AnswerCols - 1) / l.AnswerCols
		panelH = min(panelH, tall(float32(used), uprightRow))
	}
	l.pad, l.gap = f.pad, f.gap
	l.Panel = rl.NewRectangle(sideMargin, l.Dock.Y-f.air-panelH, width,
		panelH)

	top := l.Head.Bottom() + f.clear + spare/2
	inkTop := top + praiseH(f.praise, f.lines, in.TextScale) + f.clear
	mid := inkTop + zoom*(inkH-band.Height/2)
	const block = notation.BlockBottom - notation.BlockTop
	// the words have one place, whatever is asked: from where most staffs
	// begin, or, where the highest notes have that room, under the staff
	if f.over == 0 {
		x := in.W/2 - PageStaffW*zoom/2
		l.Praise = overStaff(x, in.W-sideMargin-x, top+praiseAir,
			f.praise, f.lines, in.TextScale)
		// up, clear of the sign of the highest note, but not onto the
		// header
		r := l.Praise.Room
		r.Y -= max(0, min(r.Y-l.Head.Bottom(),
			r.Y+r.Height-(inkTop-signOver*zoom)))
		l.Praise.MoveTo(r)
	} else {
		h := min(zoom, uprightZoom(width, in.wordsStaff())) * block
		l.wordsUnder(in, rl.NewRectangle(sideMargin, mid-h/2, width, h),
			l.Dock.Y-f.air-mostH)
	}
	l.Feed = l.Praise.Room
	// a longer staff is drawn smaller about the same middle
	zoom = min(zoom, uprightZoom(width, in.StaffW))
	h := zoom * block
	l.Staff = rl.NewRectangle(sideMargin, mid-h/2, width, h)
}

// signOver is how far over the band the sharp of the highest note reaches, a
// little rounded up: A sharp in the F clef, in the staff's own units.
const signOver = 27

// leastCircle is the narrowest circle with names that can be read; under a
// staff with less room for it, the circle goes beside the staff.
const leastCircle, widestBeside = 320, 400

// circleBeside places the circle's lesson on a low upright screen, a
// tablet's or a browser's: the praise on a line of its own, and under it the
// staff on the left and the circle on the right, as lying down.
func (l *Phone) circleBeside(in PhoneIn) {
	f := fittings[len(fittings)-1]
	l.dock(in, f.controls)
	top := l.Head.Bottom() + f.clear
	l.Praise = overStaff(sideMargin, in.W-2*sideMargin, top+praiseAir,
		f.praise, 1, in.TextScale)
	l.Feed = l.Praise.Room
	top += l.Praise.Room.Height + f.clear
	high := l.Dock.Y - f.air - top
	side := min(high, widestBeside)
	l.pad, l.gap = f.pad, f.gap
	l.Panel = rl.NewRectangle(in.W-sideMargin-side, top+(high-side)/2,
		side, side)
	l.Staff = LayStaff(rl.NewRectangle(sideMargin, top,
		l.Panel.X-look.Pad-sideMargin, high), in.StaffW)
}

// uprightZoom is how large a staff of the given length is drawn upright
// where nothing but the width holds it back, as LayStaff has it.
func uprightZoom(width, length float32) float32 {
	return min(2.2, width/(length+40))
}

// dock places the piano and the controls along the bottom of an upright
// screen. The piano is on top in the dock, the drawn case filling its room
// rail to wood, so no gap stands over it; the controls, ctrlH tall, under
// it, where the thumbs are, their outer corners running along the screen's.
func (l *Phone) dock(in PhoneIn, ctrlH float32) {
	W, H := in.W, in.H
	pianoH := min(440, H*0.26)
	pianoW := W - 2*look.Pad
	if H < tabletShape*W {
		// with one octave the piano is about 0.4 as tall as it is
		// wide: on a tablet it is narrower, or it would take the
		// staff's room
		pianoH = H * 0.22
		pianoW = min(pianoW, pianoH/0.4)
	}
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
	l.Piano = rl.NewRectangle((W-pianoW)/2, l.Dock.Y+top, pianoW, pianoH)
	l.PianoView = piano.Between(l.Piano.X, l.Piano.Width, l.Piano.Y,
		l.Piano.Y+l.Piano.Height, in.Scale)
	// the width decides how tall the piano is drawn, and it may be lower
	// than its room or taller: the dock is made to fit, so it stands a
	// gap from the controls as from the top
	d := piano.Drawn(l.PianoView)
	if d.Height > 0 && d.Height != l.Piano.Height {
		short := l.Piano.Height - d.Height
		l.Dock.Y += short
		l.Dock.Height -= short
		l.Piano = rl.NewRectangle(l.Piano.X, l.Piano.Y+short,
			l.Piano.Width, d.Height)
		// the drawn rail on the room's top
		l.PianoView.Y += l.Piano.Y - d.Y
	}
	l.PianoTop = l.Piano.Y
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

// leastTap is the least height of an answer lying down.
const leastTap = 56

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

// layChoices lays n answers out in cols columns on area, the rows gap apart,
// filling it; a last row with fewer stands in the middle. None is taller than
// tallest.
func layChoices(area rl.Rectangle, n, cols int, gap,
	tallest float32) []rl.Rectangle {
	const beside = look.Pad
	rows := (n + cols - 1) / cols
	w := (area.Width - float32(cols-1)*beside) / float32(cols)
	h := min(tallest,
		(area.Height-float32(rows-1)*gap)/float32(rows))
	top := area.Y +
		(area.Height-(float32(rows)*h+float32(rows-1)*gap))/2
	out := make([]rl.Rectangle, n)
	for i := range out {
		row := i / cols
		inRow := cols
		if row == rows-1 {
			inRow = n - row*cols
		}
		full := float32(inRow)*w + float32(inRow-1)*beside
		left := area.X + (area.Width-full)/2
		out[i] = rl.NewRectangle(left+float32(i%cols)*(w+beside),
			top+float32(row)*(h+gap), w, h)
	}
	return out
}
