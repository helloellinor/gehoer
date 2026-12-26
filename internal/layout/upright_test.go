package layout

import (
	"fmt"
	"testing"

	"gehoer/internal/notation"
	"gehoer/internal/piano"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// uprightScreen is a screen held upright, by its height on a canvas 800
// wide.
type uprightScreen struct {
	name   string
	height float32
	hole   rl.Rectangle
}

// uprightScreens are the smallest the game is made for, some phones, and
// tablets.
var uprightScreens = []uprightScreen{
	{name: "iPhone 8, bars showing", height: 800. * 559 / 375},
	{name: "iPhone 8", height: 800. * 667 / 375},
	{name: "iPhone 14, bars showing", height: 800. * 664 / 390},
	{name: "a tall phone", height: 800. * 2392 / 1080,
		hole: rl.NewRectangle(384, 11, 80, 56)},
	{name: "a tablet, bars showing", height: 800. * 954 / 768},
	{name: "a tablet", height: 800. * 1024 / 768},
}

// mostAnswers is the most answers a lesson has: every interval.
const mostAnswers = 12

// scaleW is how long a scale's staff is, the longest a question is
// asked on.
const scaleW = StaffLead + 8*64

// in is what a screen is laid out from.
func (s uprightScreen) in(n int, staffW float32) PhoneIn {
	return PhoneIn{
		Canvas: Canvas{W: 800, H: s.height, Scale: 1.35,
			TextScale: 1.5, Hole: s.hole},
		Choices: n, StaffW: staffW}
}

// staffInk is all the ink a staff in room can have: the lines and the
// band, which is as tall as the notes may stand high and low.
func staffInk(room rl.Rectangle) rl.Rectangle {
	zoom := room.Height / (notation.BlockBottom - notation.BlockTop)
	band := notation.BandRect(0, 1, notation.BlockLine)
	return rl.NewRectangle(room.X,
		room.Y+(band.Y-notation.BlockTop)*zoom,
		room.Width, band.Height*zoom)
}

// Upright the staff, the piano and the praise stand in the same place
// whatever is asked and however many answers there are; and the praise's
// room touches neither the staff's ink nor the buttons.
func TestUprightStandsStill(t *testing.T) {
	for _, s := range uprightScreens {
		asked := map[string]PhoneIn{}
		for n := 1; n <= mostAnswers; n++ {
			in := s.in(n, PageStaffW)
			asked[fmt.Sprint(n, " answers")] = in
			in.Free = true
			asked[fmt.Sprint(n, " in free practice")] = in
			asked[fmt.Sprint(n, " scales")] = s.in(n, scaleW)
		}
		// the circle's lessons are laid out by themselves: the circle
		// takes more room than any answers do
		in := s.in(6, PageStaffW)
		in.Circle = true
		circle := LayPhone(in)
		for _, d := range standsStill(circle, circle) {
			t.Errorf("%s, the circle: %s", s.name, d)
		}

		first := LayPhone(s.in(2, PageStaffW))
		for what, in := range asked {
			l := LayPhone(in)
			if b := l.Choices[0]; b.Height > uprightRow {
				t.Errorf("%s, %s: an answer is %.0f tall",
					s.name, what, b.Height)
			}
			for _, d := range standsStill(first, l) {
				t.Errorf("%s, %s: %s", s.name, what, d)
			}
		}
	}
}

// standsStill lists what is wrong with l, beside first, the same screen
// with another question.
func standsStill(first, l Phone) (wrong []string) {
	if l.Staff != first.Staff {
		wrong = append(wrong, fmt.Sprintf("the staff at %v, not %v",
			l.Staff, first.Staff))
	}
	if l.Piano != first.Piano || l.PianoView != first.PianoView {
		wrong = append(wrong, fmt.Sprintf("the piano at %v, not %v",
			l.Piano, first.Piano))
	}
	if l.Praise != first.Praise {
		wrong = append(wrong, fmt.Sprintf("the praise at %v, not %v",
			l.Praise, first.Praise))
	}
	praise, ink := l.Praise.Room, staffInk(l.Staff)
	if rl.CheckCollisionRecs(praise, ink) {
		wrong = append(wrong, fmt.Sprintf(
			"the praise, %v, is on the staff, %v", praise, ink))
	}
	for i, b := range l.Choices {
		if rl.CheckCollisionRecs(praise, b) {
			wrong = append(wrong, fmt.Sprintf(
				"the praise, %v, is on button %d, %v", praise,
				i+1, b))
		}
	}
	return append(wrong, inTurn(l, praise, ink)...)
}

// inTurn lists which of an upright screen's parts do not stand clear of the
// one over them: the header, the praise, the staff, the answers' panel, the
// dock, and in it the piano and the controls.
func inTurn(l Phone, praise, ink rl.Rectangle) (wrong []string) {
	drawn := piano.Drawn(l.PianoView)
	parts := []struct {
		name string
		r    rl.Rectangle
	}{{"header", l.Head.Panel}, {"praise", praise}, {"staff", ink},
		{"panel", l.Panel}, {"piano", drawn},
		{"controls", l.Next.Rect}}
	for i, p := range parts[1:] {
		over := parts[i]
		if air := p.r.Y - (over.r.Y + over.r.Height); air < 5 {
			wrong = append(wrong, fmt.Sprintf(
				"%.1f between the %s and the %s", air,
				over.name, p.name))
		}
	}
	return wrong
}

// The pencil of free practice stands on the header, clear of the stars over
// it and of the praise under it. It hung out over the edge, and a long
// praise ran into it.
func TestPencilClearOfThePraise(t *testing.T) {
	for _, s := range uprightScreens {
		in := s.in(mostAnswers, PageStaffW)
		in.Free = true
		l := LayPhone(in)
		r, stars := l.Head.UnderStars(90), l.Head.Stars.Rect
		if r.Y < stars.Y+stars.Height+5 || r.Height < 60 ||
			r.Y+r.Height > l.Head.Bottom()-5 ||
			rl.CheckCollisionRecs(r, l.Praise.Room) {
			t.Errorf("%s: the pencil at %v, the stars at %v and "+
				"the praise at %v", s.name, r, stars,
				l.Praise.Room)
		}
	}
}

// An answer can be hit with a finger and the staff read, on every screen
// upright and with the most answers there are: the least is told here, so
// nothing shrinks unseen.
func TestUprightLeast(t *testing.T) {
	const row, staffLines = 52, 40
	for _, s := range uprightScreens {
		l := LayPhone(s.in(mostAnswers, PageStaffW))
		least := float32(row)
		if s.height < tabletShape*800 {
			least = tabletRow
		}
		b := l.Choices[0]
		if b.Height < least || b.Width < narrowestAnswer {
			t.Errorf("%s: an answer is %.0f × %.0f", s.name,
				b.Width, b.Height)
		}
		zoom := l.Staff.Height /
			(notation.BlockBottom - notation.BlockTop)
		lines := notation.StaffSpacesToPixels(4) * zoom
		if lines < staffLines {
			t.Errorf("%s: the staff's lines are %.0f tall", s.name,
				lines)
		}
		few := LayPhone(s.in(2, PageStaffW)).Choices[0]
		t.Logf("%s: praise %.0f in %d, staff %.0f tall, answers "+
			"%.0f × %.0f to %.0f × %.0f, controls %.0f, piano "+
			"%.0f × %.0f", s.name, l.Praise.Size, l.Praise.Lines,
			lines, b.Width, b.Height, few.Width, few.Height,
			l.Next.Rect.Height, l.Piano.Width, l.Piano.Height)
	}
}
