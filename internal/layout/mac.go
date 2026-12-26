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

// EscUnder is the Mac's small back button, a little under a title whose
// capitals are capH high, its left edge at the margin.
func EscUnder(capH float32) rl.Rectangle {
	// the air over it, and a third over the octave of that: 40.3
	const gap, h = 16, 16 * look.MajorTenth
	return rl.NewRectangle(look.Margin, look.Margin+capH+gap, 90, h)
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
	// StaffW is the shortest staff the question can do with. The staff is
	// longer only where it must be.
	StaffW float32
	// Page is whether the staff is that of a page of its own, PageStaffW
	// long, and not the exercise's.
	Page bool
	// Title is where the title's line begins.
	Title float32
	// PianoRoom is the room over and under the piano, PianoH its height
	// where there is room for all of it, and PianoBreadth its share of
	// the width.
	PianoRoom, PianoH, PianoBreadth float32
	// StaffMoved is how far the layout tool has dragged the staff.
	StaffMoved rl.Vector2
}

// Mac is where the parts stand. What the layout tool has dragged is
// not in it, but for the staff, which the piano keeps under.
type Mac struct {
	// Staff is the staff's room, as wide as the staff is long. A room
	// higher than the staff has it in its middle (notation.PlaceStaff).
	Staff rl.Rectangle
	// Praise is the room of the words that flash, over the staff.
	Praise PraiseRoom
	// pianoView is where the 3D piano is drawn.
	PianoView          rl.Rectangle
	PianoH, AnswersTop float32
	Cols               int            // how many answers stand in a row
	Choices            []rl.Rectangle // each answer, on its row
	Circle             Circle         // in the circle's lessons
	Replay, Next, Mode rl.Rectangle
	pianoEnd           float32 // how far down the piano's room goes
	rowH               float32 // how tall an answer is
}

// macControlsY is the top of the row of control buttons on the Mac, at the
// foot of the window, above the clock along its bottom edge.
const macControlsY = ScreenHeightMac - 12 - 22 - look.ButtonH

// ScreenHeightMac is the height of the Mac's canvas.
const ScreenHeightMac = 800

// LayMac works out where everything stands.
func LayMac(in MacIn) Mac {
	l := Mac{Cols: in.columns(), rowH: look.ButtonH}
	l.middle(in)
	if in.Circle {
		// the right half; the staff has the left (Sak 226)
		l.Circle = layCircle(rl.NewRectangle(in.W/2, l.Staff.Y,
			in.W/2-look.Margin, l.Staff.Height))
	}
	l.rows(in)
	l.controls(in)
	l.piano(in)
	return l
}

// columns is how many answers stand in a row: four, or, when there are more
// than eight, six or five, if their names still fit at full size, so there
// are two rows, not three, and the piano keeps its size.
func (in MacIn) columns() int {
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
func (in MacIn) columnW(cols int) float32 {
	return (in.W - 2*look.Margin - float32(cols-1)*look.ButtonGap) /
		float32(cols)
}

// macRows is how many rows of answers there is always room for. More, as
// when every chord there is is asked by its long name, are macLowRow tall.
const macRows, macLowRow = 2, 44

// middle lays out what stands between the title and the control buttons: the
// praise, the staff, the piano and the answers, one under the other. The
// answers have room for two rows however many they are, a single one in the
// middle of it, so the staff and the piano stand still from one question to
// the next. The piano has what the others leave; a third row takes some of
// it.
func (l *Mac) middle(in MacIn) {
	const block = float32(notation.BlockBottom - notation.BlockTop)
	under := in.Title + MacExerciseTitle*in.TextScale + 8
	bottom := float32(macControlsY - look.ButtonGap)
	// how much further the notes reach than the staff's block, over it and
	// under it
	past := notesInk - block/2
	// the staff right under the praise
	top := under + PraisedH(in.TextScale) + past
	// where a circle beside the staff begins, and so the staff's room
	beside := under + 20*in.TextScale + 8
	staffH, ink := block, notesInk
	switch {
	case in.Circle:
		// the circle is staff and answers in one: no rows under the
		// piano, which stands on the control buttons' gap. The circle
		// stands beside the staff, and both have all the height over
		// the piano (the staff in its middle, notation.PlaceStaff)
		top = beside
		l.PianoH, l.AnswersTop = 150, bottom+in.PianoRoom
		l.pianoEnd = bottom
		staffH = bottom - l.PianoH - in.PianoRoom - top
	case in.Beside:
		// the page of key signatures: the praise would lie on the back
		// button, both at the margin, so the staff stands lower: in a
		// room so much higher, from the circle's top
		const higher = 115
		top, staffH, ink = beside, block+higher, signsInk
	default:
		used := (in.Choices + l.Cols - 1) / l.Cols
		if used > macRows {
			l.rowH = macLowRow
		}
		height := func(rows int) float32 {
			return float32(rows)*l.rowH +
				float32(rows-1)*look.ButtonGap
		}
		answersH := height(max(macRows, used))
		from := top + block + past + in.PianoRoom
		l.PianoH = min(in.PianoH, max(60, bottom-answersH-
			in.PianoRoom-from))
		l.pianoEnd = from + l.PianoH
		l.AnswersTop = bottom - (answersH+height(used))/2
	}
	length, x := float32(ExerciseStaffW), float32(0)
	if in.Page || in.Beside {
		length = PageStaffW
	}
	if in.Beside {
		// the staff on the left, the circle beside it (Sak 226)
		x = look.Margin
	} else {
		x = (in.W-length)/2 + in.StaffMoved.X
		top += in.StaffMoved.Y
	}
	l.Praise = PraiseOver(x, top+staffH/2-ink, length, in.TextScale)
	// a wrong scale beside the right one may need a longer staff: it grows
	// to the right, and to the left only when it is at the margin
	length = max(length, in.StaffW)
	if !in.Beside {
		x = max(look.Margin, min(x, in.W-look.Margin-length))
	}
	l.Staff = rl.NewRectangle(x, top, length, staffH)
}

// rows places the answers, a last row with fewer in the middle.
func (l *Mac) rows(in MacIn) {
	const gap = float32(look.ButtonGap)
	h := l.rowH
	n, w := in.Choices, in.columnW(l.Cols)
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
			l.AnswersTop+float32(row)*(h+gap), w, h)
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
	// the band over the hidden notes reaches lower than the staff's block
	above := max(l.Staff.Y+l.Staff.Height,
		l.Staff.Y+l.Staff.Height/2+notesInk)
	l.PianoView = piano.Between((in.W-w)/2, w, above+in.PianoRoom,
		l.pianoEnd, in.Scale)
}
