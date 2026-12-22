package game

import (
	"gehoer/internal/look"
	"gehoer/internal/piano"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the parts of the Mac's exercise screen stand. Pure, as
// phonelayout.go is: macLayoutNow (mac.go) hands in what it needs to know.

// The Mac's titles stand up in the top left corner, their capitals as far
// down from the top as the margin is in from the left.
const (
	// macExerciseTitle is the size of the exercise's: larger since the
	// back button came closer (Sak 98).
	macExerciseTitle = 46
	// macMenuTitle is a page's: a major third over it, 57.96.
	macMenuTitle = macExerciseTitle * look.MajorThird
)

// macRowTop is where a menu page's content begins on the Mac: under
// the title, its line and the back button. The lists scroll from
// there.
const macRowTop = 202

// macRoom is the room of a page's content on the Mac: under the title, down
// to foot over the window's lower edge.
func macRoom(c canvas, foot float32) rl.Rectangle {
	return rl.NewRectangle(look.Margin, macRowTop, c.W-2*look.Margin,
		c.H-foot-macRowTop)
}

// macTitleY is where to draw a title of the given size in font f so its
// capitals begin at the margin.
func macTitleY(f rl.Font, size, textScale float32) float32 {
	over := float32(rl.GetGlyphInfo(f, 'H').OffsetY)
	return look.Margin - over*size*textScale/float32(f.BaseSize)
}

// escUnder is the Mac's small back button, a little under a title whose
// capitals are capH high, its left edge at the margin.
func escUnder(capH float32) rl.Rectangle {
	// the air over it, and a third over the octave of that: 40.3
	const gap, h = 16, 16 * look.MajorTenth
	return rl.NewRectangle(look.Margin, look.Margin+capH+gap, 90, h)
}

// macIn is all that the Mac's exercise screen is laid out from. Every field
// can be compared, as phoneIn's can.
type macIn struct {
	canvas
	Choices int  // how many answers there are
	Free    bool // free practice: there is a button for the direction
	Circle  bool // the answers stand on the circle of fifths
	// Beside is whether a circle stands beside the staff: in the
	// circle's lessons and on the page of key signatures.
	Beside bool
	// Widest is how wide the widest answer's name is at full size. It is
	// only looked at when there are more than eight.
	Widest float32
	StaffW float32 // how long the staff is
	// Title is where the title's line begins.
	Title float32
	// BandBottom is how far down the band over the hidden notes
	// reaches; 0 while there is none.
	BandBottom float32
	// PianoRoom is the room over and under the piano, PianoH its height
	// where there is room for all of it, and PianoBreadth its share of
	// the width.
	PianoRoom, PianoH, PianoBreadth float32
	// StaffMoved is how far the layout tool has dragged the staff.
	StaffMoved rl.Vector2
}

// macLayout is where the parts stand. What the layout tool has dragged is
// not in it, but for the staff, which the piano keeps under.
type macLayout struct {
	staff rl.Rectangle
	// pianoView is where the 3D piano is drawn.
	pianoView          rl.Rectangle
	pianoH, answersTop float32
	cols               int            // how many answers stand in a row
	choices            []rl.Rectangle // each answer, on its row
	circle             circleLayout   // in the circle's lessons
	replay, next, mode rl.Rectangle
}

// macControlsY is the top of the row of control buttons on the Mac, at the
// foot of the window, above the clock along its bottom edge.
const macControlsY = ScreenHeightMac - 12 - 22 - look.ButtonH

// ScreenHeightMac is the height of the Mac's canvas.
const ScreenHeightMac = 800

// layMac works out where everything stands.
func layMac(in macIn) macLayout {
	l := macLayout{cols: in.columns()}
	l.middle(in)
	if in.Circle {
		// the right half; the staff has the left (Sak 226)
		l.circle = layCircle(rl.NewRectangle(in.W/2, l.staff.Y,
			in.W/2-look.Margin, l.staff.Height))
	}
	l.rows(in)
	l.controls(in)
	l.piano(in)
	return l
}

// columns is how many answers stand in a row: four, or, when there are more
// than eight, six or five, if their names still fit at full size, so there
// are two rows, not three, and the piano keeps its size.
func (in macIn) columns() int {
	if in.Choices <= 8 {
		return 4
	}
	for _, cols := range [...]int{6, 5} {
		if in.Widest <= in.columnW(cols)-20 {
			return cols
		}
	}
	return 4
}

// columnW is how wide each of cols columns is.
func (in macIn) columnW(cols int) float32 {
	return (in.W - 2*look.Margin - float32(cols-1)*look.ButtonGap) /
		float32(cols)
}

// middle lays out what stands between the title and the control buttons: the
// staff, the piano and the answers, one under the other with the same room
// between, the whole kept together in the middle of the room there is. The
// flashes are written in the staff's own room above its lines, as on the
// phone lying down, so it may stand right under the title. When the answers
// take so many rows that it does not all fit, the piano gives way.
func (l *macLayout) middle(in macIn) {
	const block = float32(staffBlockBottom - staffBlockTop)
	// under the title and its line
	top := in.Title + macExerciseTitle*in.TextScale + 8 +
		20*in.TextScale + 8
	bottom := float32(macControlsY - look.ButtonGap)
	staffH := block
	if in.Circle {
		// the circle is staff and answers in one: no rows under the
		// piano, which stands on the control buttons' gap. The circle
		// stands beside the staff, and both have all the height over
		// the piano (the staff in its middle, staffBlockAt)
		l.pianoH, l.answersTop = 150, bottom+in.PianoRoom
		staffH = l.answersTop - 2*in.PianoRoom - l.pianoH - top
	} else {
		rows := float32((in.Choices + l.cols - 1) / l.cols)
		answersH := rows*look.ButtonH + (rows-1)*look.ButtonGap
		// what the piano may have
		rest := bottom - top - block - 2*in.PianoRoom - answersH
		l.pianoH = min(in.PianoH, max(60, rest))
		// what is over, shared above and below
		top += max(0, (rest-l.pianoH)/2)
		l.answersTop = top + block + in.PianoRoom + l.pianoH +
			in.PianoRoom
	}
	if in.Beside {
		// the staff on the left, the circle beside it (Sak 226)
		l.staff = rl.NewRectangle(look.Margin, top, in.StaffW, staffH)
		return
	}
	l.staff = rl.NewRectangle((in.W-in.StaffW)/2+in.StaffMoved.X,
		top+in.StaffMoved.Y, in.StaffW, staffH)
}

// rows places the answers, a last row with fewer in the middle.
func (l *macLayout) rows(in macIn) {
	const h, gap = float32(look.ButtonH), float32(look.ButtonGap)
	n, w := in.Choices, in.columnW(l.cols)
	l.choices = make([]rl.Rectangle, n)
	for i := range l.choices {
		row := i / l.cols
		inRow := l.cols
		if row == (n-1)/l.cols {
			inRow = n - row*l.cols
		}
		left := (in.W - (float32(inRow)*w + float32(inRow-1)*gap)) / 2
		l.choices[i] = rl.NewRectangle(
			left+float32(i%l.cols)*(w+gap),
			l.answersTop+float32(row)*(h+gap), w, h)
	}
}

// controls places the control buttons on the columns of the answers above:
// «Neste», the one most pressed, spans the two middle ones; with no
// direction to choose, the two buttons share the row half and half.
func (l *macLayout) controls(in macIn) {
	const h, gap = look.ButtonH, look.ButtonGap
	col := (in.W - 2*look.Margin - 3*gap) / 4
	at := func(from, span int) rl.Rectangle {
		return rl.NewRectangle(look.Margin+float32(from)*(col+gap),
			macControlsY, float32(span)*col+float32(span-1)*gap, h)
	}
	l.replay, l.next, l.mode = at(0, 1), at(1, 2), at(3, 1)
	if !in.Free {
		l.replay, l.next = at(0, 2), at(2, 2)
	}
}

// piano places the 3D piano: wide, centred on the window, and between the
// staff above and the answers below with the same room on both sides: more
// than the answers stand apart, so the wood does not read as one more row of
// them.
func (l *macLayout) piano(in macIn) {
	w := min(1000, (in.W-2*look.Margin)*in.PianoBreadth)
	// the band over the hidden notes may reach lower than the staff
	above := max(l.staff.Y+l.staff.Height, in.BandBottom)
	l.pianoView = piano.Between((in.W-w)/2, w, above+in.PianoRoom,
		l.answersTop-in.PianoRoom, in.Scale)
}
