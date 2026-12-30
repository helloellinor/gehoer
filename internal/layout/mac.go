package layout

import (
	"gehoer/internal/look"
	"gehoer/internal/notation"
	"gehoer/internal/piano"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the parts of the Mac's exercise screen stand. Pure, as
// phone.go is: macLayoutNow (game's mac.go) hands in what it needs to know.

// The Mac's titles stand up in the top left corner, their capitals as far
// down from the top as the margin is in from the left.
const (
	// MacExerciseTitle is the size of the exercise's: larger since the
	// back button came closer (Sak 98).
	MacExerciseTitle = 46
	// MacMenuTitle is a page's: a major third over it, 57.96.
	MacMenuTitle = MacExerciseTitle * look.MajorThird
)

// macRowTop is where a menu page's content begins on the Mac: under
// the title, its line and the back button. The lists scroll from
// there.
const macRowTop = 202

// MacRoom is the room of a page's content on the Mac: under the title, down
// to foot over the window's lower edge.
func MacRoom(c Canvas, foot float32) rl.Rectangle {
	return rl.NewRectangle(look.Margin, macRowTop, c.W-2*look.Margin,
		c.H-foot-macRowTop)
}

// MacTitleY is where to draw a title of the given size in font f so its
// capitals begin at the margin.
func MacTitleY(f rl.Font, size, textScale float32) float32 {
	over := float32(rl.GetGlyphInfo(f, 'H').OffsetY)
	return look.Margin - over*size*textScale/float32(f.BaseSize)
}

// escW is how wide the Mac's back button is, and FlashLeft the least a flash
// over the staff begins from the left: clear of that button.
const (
	escW      = 90
	FlashLeft = look.Margin + escW + look.Pad
)

// EscUnder is the Mac's small back button, a little under a title whose
// capitals are capH high, its left edge at the margin.
func EscUnder(capH float32) rl.Rectangle {
	// the air over it, and a third over the octave of that: 40.3
	const gap, h = 16, 16 * look.MajorTenth
	return rl.NewRectangle(look.Margin, look.Margin+capH+gap, escW, h)
}

// MacIn is all that the Mac's exercise screen is laid out from. Every field
// can be compared, as PhoneIn's can.
type MacIn struct {
	Canvas
	Choices int  // how many answers there are
	Free    bool // free practice: there is a button for the direction
	Circle  bool // the answers stand on the circle of fifths
	// Beside is whether a circle stands beside the staff: in the
	// circle's lessons and on the page of key signatures.
	Beside bool
	// Widest is how wide the widest answer's name is at full size. It is
	// only looked at when there are more than eight.
	Widest float32
	// StaffW is how long the staff is: the same through a run, as the
	// staff stands in the middle (staff.View's Least).
	StaffW float32
	// Title is where the title's line begins.
	Title float32
	// PianoRoom is the room over and under the piano, PianoH the most it
	// may be high, and PianoBreadth its share of the width.
	PianoRoom, PianoH, PianoBreadth float32
	// StaffMoved is how far the layout tool has dragged the staff.
	StaffMoved rl.Vector2
}

// Mac is where the parts stand. What the layout tool has dragged is
// not in it, but for the staff, which the piano keeps under.
type Mac struct {
	Staff rl.Rectangle
	// pianoView is where the 3D piano is drawn.
	PianoView          rl.Rectangle
	PianoH, AnswersTop float32
	Cols               int            // how many answers stand in a row
	Choices            []rl.Rectangle // each answer, on its row
	Circle             Circle         // in the circle's lessons
	Replay, Next, Mode rl.Rectangle
}

// macControlsY is the top of the row of control buttons on the Mac, at the
// foot of the window, above the clock along its bottom edge.
const macControlsY = ScreenHeightMac - 12 - 22 - look.ButtonH

// ScreenHeightMac is the height of the Mac's canvas.
const ScreenHeightMac = 800

// LayMac works out where everything stands.
func LayMac(in MacIn) Mac {
	l := Mac{Cols: in.columns()}
	l.middle(in)
	if in.Circle {
		l.Circle = circleBeside(in.Canvas, l.Staff)
	}
	l.rows(in)
	l.controls(in)
	l.piano(in)
	return l
}

// The text of the answers: as large as it is, and the least it is made to
// have two rows of them and not three.
const answerText, leastAnswerText = 24, 18

// columns is how many answers stand in a row: four, or, when there are more
// than eight, six or five, if their names fit there, at full size or a little
// smaller, so there are two rows.
func (in MacIn) columns() int {
	if in.Choices <= 8 {
		return 4
	}
	for _, size := range [...]float32{answerText, leastAnswerText} {
		for _, cols := range [...]int{6, 5} {
			if in.Choices <= 2*cols && in.Widest*size/answerText <=
				in.columnW(cols)-20 {
				return cols
			}
		}
	}
	return 4
}

// columnW is how wide each of cols columns is.
func (in MacIn) columnW(cols int) float32 {
	return (in.W - 2*look.Margin - float32(cols-1)*look.ButtonGap) /
		float32(cols)
}

// The Mac's question, from the title down: a strip for the words that flash,
// the staff with its band, the piano, the answers and the controls. Each has
// a place of its own that hangs on nothing but the window, so none moves
// another and none lies over another (the user, 2026-12-30: "I don't want
// the staff to change sizes. But I also don't want the praise text
// overlapping with it. And I don't want the addition of answer buttons
// moving any of those things.").
const (
	// PraiseLine is the line the words stand on, and PraiseMost the
	// largest they are. Their tails and their dance end over the band.
	PraiseLine, PraiseMost = 137, 46
	// macBandTop is where the band begins, which reaches as high as any
	// note, and bandOver how far it goes over the staff's room at the top
	// and at the foot (notation.BandRect).
	macBandTop, bandOver = 154, 6
	// answersH is the room of the answers: two rows, however many there
	// are.
	answersH = 2*look.ButtonH + look.ButtonGap
	// lowGap is between the rows when there are more than two in it.
	lowGap = 8
	// circlePianoRoom is the room over and under the piano in the
	// circle's lessons.
	circlePianoRoom = 24
	// MacFrameGap is the gap of the bonus round's gold frame round the
	// piano: it stands clear of the band over it and the answers under it
	// (BonusFrameThick).
	MacFrameGap = 6
)

// middle lays out what stands between the title and the control buttons: the
// staff, the piano and the answers, one under the other.
//
// Beside a circle the staff stands in the middle of a higher room, where the
// strip over it is free too.
func (l *Mac) middle(in MacIn) {
	const block = float32(notation.BlockBottom - notation.BlockTop)
	top := float32(macBandTop + bandOver)
	bottom := float32(macControlsY - look.ButtonGap)
	staffH := block
	if in.Beside {
		top = in.Title + MacExerciseTitle*in.TextScale + overCircle
		staffH = signatureFoot(in.H) - top
	}
	if in.Circle {
		// the circle is staff and answers in one: no rows under the
		// piano, which stands on the control buttons' gap. The circle
		// stands beside the staff, and both have all the height over
		// the piano (the staff in its middle, notation.PlaceStaff)
		l.PianoH, l.AnswersTop = 150, bottom+circlePianoRoom
		staffH = bottom - circlePianoRoom - l.PianoH - top
	} else {
		l.AnswersTop = bottom
		if in.Choices > 0 {
			l.AnswersTop -= answersH
		}
		l.PianoH = min(in.PianoH, l.AnswersTop-in.PianoRoom-
			(macBandTop+bandOver+block+bandOver+in.PianoRoom))
	}
	if in.Beside {
		// the staff on the left, the circle beside it (Sak 226), as
		// wide as the staff's room is high
		left, _ := besideCircle(in.W, in.StaffW, staffH)
		l.Staff = rl.NewRectangle(left, top, in.StaffW, staffH)
		return
	}
	l.Staff = rl.NewRectangle((in.W-in.StaffW)/2+in.StaffMoved.X,
		top+in.StaffMoved.Y, in.StaffW, staffH)
}

// overCircle is the air between the title and a circle beside the staff.
const overCircle = 36

// mostBeside is the most air there is at each side of a staff and the circle
// beside it, and between the two.
const mostBeside = 6 * look.Pad

// besideCircle is the one rule for a staff with a circle at its right, the
// circle as wide as it is high: the same air from the window's edge to the
// staff, from the staff to the circle, and from the circle to the other edge.
// It grows with the window up to mostBeside; in a wider one the two keep
// together in the middle. The staff begins at left.
func besideCircle(w, staffW, circle float32) (left, air float32) {
	air = min(mostBeside, (w-staffW-circle)/3)
	return (w - staffW - air - circle) / 2, air
}

// circleBeside is the circle at the right of a staff placed by besideCircle,
// whose room is as high as the circle.
func circleBeside(c Canvas, staff rl.Rectangle) Circle {
	d := staff.Height
	_, air := besideCircle(c.W, staff.Width, d)
	return layCircle(rl.NewRectangle(staff.X+staff.Width+air, staff.Y,
		d, d))
}

// rows places the answers, a last row with fewer in the middle. More than two
// rows are lower ones, in the same room.
func (l *Mac) rows(in MacIn) {
	const gap = float32(look.ButtonGap)
	n, w := in.Choices, in.columnW(l.Cols)
	h, down := float32(look.ButtonH), gap
	if rows := float32((n + l.Cols - 1) / l.Cols); rows > 2 {
		down = lowGap
		h = (answersH - (rows-1)*down) / rows
	}
	l.Choices = make([]rl.Rectangle, n)
	for i := range l.Choices {
		row := i / l.Cols
		inRow := l.Cols
		if row == (n-1)/l.Cols {
			inRow = n - row*l.Cols
		}
		left := (in.W - (float32(inRow)*w + float32(inRow-1)*gap)) / 2
		l.Choices[i] = rl.NewRectangle(
			left+float32(i%l.Cols)*(w+gap),
			l.AnswersTop+float32(row)*(h+down), w, h)
	}
}

// controls places the control buttons on the columns of the answers above:
// «Neste», the one most pressed, spans the two middle ones; with no
// direction to choose, the two buttons share the row half and half.
func (l *Mac) controls(in MacIn) {
	const h, gap = look.ButtonH, look.ButtonGap
	col := (in.W - 2*look.Margin - 3*gap) / 4
	at := func(from, span int) rl.Rectangle {
		return rl.NewRectangle(look.Margin+float32(from)*(col+gap),
			macControlsY, float32(span)*col+float32(span-1)*gap, h)
	}
	l.Replay, l.Next, l.Mode = at(0, 1), at(1, 2), at(3, 1)
	if !in.Free {
		l.Replay, l.Next = at(0, 2), at(2, 2)
	}
}

// piano places the 3D piano: wide, centred on the window, and between the
// staff above and the answers below with the same room on both sides: more
// than the answers stand apart, so the wood does not read as one more row of
// them.
func (l *Mac) piano(in MacIn) {
	w := min(1000, (in.W-2*look.Margin)*in.PianoBreadth)
	top := l.Staff.Y + l.Staff.Height
	if in.Circle {
		top += circlePianoRoom
	} else {
		// the band may reach lower than the staff's room, and the room
		// for it is there whether it does or not
		top += bandOver + in.PianoRoom
	}
	l.PianoView = piano.Between((in.W-w)/2, w, top, top+l.PianoH,
		in.Scale)
}
