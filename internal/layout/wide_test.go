package layout

import (
	"fmt"
	"testing"

	"gehoer/internal/look"
	"gehoer/internal/notation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// lyingWidths are screens lying down, by their width on a canvas 800 high:
// two tablets, an iPhone 8, one with the browser's bar showing, and a tall
// phone.
var lyingWidths = []float32{1067, 1200, 1423, 1600, 1772}

// Lying down, as upright, the staff, the piano, the panel and the praise
// stand in the same place whatever is asked and however many answers there
// are; and the praise's room touches neither the staff's ink nor the header
// nor the panel.
func TestLyingStandsStill(t *testing.T) {
	for _, w := range lyingWidths {
		first := LayPhone(lyingAt(w, 2))
		for what, in := range lyingAsked(w) {
			l := LayPhone(in)
			for _, d := range lyingMoved(first, l) {
				t.Errorf("%v wide, %s: %s", w, what, d)
			}
		}
	}
}

// lyingAsked are the questions there can be on a screen w wide.
func lyingAsked(w float32) map[string]PhoneIn {
	asked := map[string]PhoneIn{}
	for n := 1; n <= mostAnswers; n++ {
		in := lyingAt(w, n)
		asked[fmt.Sprint(n, " answers")] = in
		in.Free = true
		asked[fmt.Sprint(n, " in free practice")] = in
		in.Free, in.StaffW = false, scaleW
		asked[fmt.Sprint(n, " scales")] = in
	}
	in := lyingAt(w, 6)
	in.Circle = true
	asked["the circle"] = in
	return asked
}

// part is something that is to stand still: where it was, and where it is
// now.
type part struct {
	name     string
	was, now rl.Rectangle
}

// moved lists those of parts that did not stand still.
func moved(parts ...part) (wrong []string) {
	for _, p := range parts {
		if p.was != p.now {
			wrong = append(wrong, fmt.Sprintf(
				"the %s at %v, not %v", p.name, p.now, p.was))
		}
	}
	return wrong
}

// lyingMoved lists what is wrong with l, beside first, the same screen with
// another question.
func lyingMoved(first, l Phone) []string {
	wrong := moved(part{"staff", first.Staff, l.Staff},
		part{"piano", first.PianoView, l.PianoView},
		part{"panel", first.Panel, l.Panel},
		part{"praise", first.Praise.Room, l.Praise.Room})
	praise, ink := l.Praise.Room, staffInk(l.Staff)
	if air := ink.Y - praise.Y - praise.Height; air < 5 {
		wrong = append(wrong, fmt.Sprintf(
			"%.1f between the praise and the staff", air))
	}
	if praise.Y < l.Panel.Y-0.1 || praise.X+praise.Width > l.Panel.X {
		wrong = append(wrong, fmt.Sprintf(
			"the praise, %v, is out of the staff's column", praise))
	}
	over := ink.Y + ink.Height - l.Panel.Y - l.Panel.Height
	if over > 1 {
		wrong = append(wrong, fmt.Sprintf(
			"the staff ends %.1f under the panel", over))
	}
	return wrong
}

// A staff longer than there is room for lying down is drawn smaller about
// its middle, and begins and ends where it always does.
func TestLongStaffLying(t *testing.T) {
	const long = 1000
	for _, w := range lyingWidths {
		in := lyingAt(w, 4)
		usual := LayPhone(in)
		in.StaffW = long
		l := LayPhone(in)
		a, b := staffEnds(usual, PageStaffW)
		c, d := staffEnds(l, long)
		if !near(a, c) || !near(b, d) {
			t.Errorf("%v wide: from %.1f to %.1f, not %.1f to %.1f",
				w, c, d, a, b)
		}
		m, n := middle(usual.Staff), middle(l.Staff)
		if !near(m, n) {
			t.Errorf("%v wide: its middle at %.1f, not %.1f", w,
				n, m)
		}
	}
}

// staffEnds is where the staff begins and ends in l, for a question that
// needs one of the length given.
func staffEnds(l Phone, length float32) (from, to float32) {
	zoom := l.Staff.Height / (notation.BlockBottom - notation.BlockTop)
	half := (length + l.StaffSnap) / 2 * zoom
	mid := l.Staff.X + l.Staff.Width/2
	return mid - half, mid + half
}

func near(a, b float32) bool { return a-b < 0.1 && b-a < 0.1 }

// middle is how far down the middle of r is.
func middle(r rl.Rectangle) float32 { return r.Y + r.Height/2 }

// macWidths are the Mac's window, by its width on a canvas 800 high: the
// narrowest there is, one of sixteen to ten and a wide one.
var macWidths = []float32{1200, 1280, 1720}

// macAt is the Mac's exercise screen, w wide, with n answers.
func macAt(w float32, n int) MacIn {
	return MacIn{
		Canvas: Canvas{W: w, H: ScreenHeightMac, Scale: 1,
			TextScale: 1},
		Choices: n, StaffW: PageStaffW, Title: 44.5,
		PianoRoom: 24, PianoH: 190, PianoBreadth: 0.85,
	}
}

// On the Mac, too, the staff, the piano and the praise stand in the same
// place whatever is asked and however many answers there are.
func TestMacStandsStill(t *testing.T) {
	for _, w := range macWidths {
		first := LayMac(macAt(w, 2))
		for n := 1; n <= mostAnswers; n++ {
			in := macAt(w, n)
			in.Free = n%2 == 0
			for _, d := range macMoved(first, LayMac(in)) {
				t.Errorf("%v wide, %d answers: %s", w, n, d)
			}
			in.StaffW = scaleW
			for _, d := range macMoved(first, LayMac(in)) {
				t.Errorf("%v wide, %d scales: %s", w, n, d)
			}
		}
	}
}

// macPraise lists what is wrong with where the praise stands in l, over a
// staff whose ink reaches so far from its middle: it is to be clear of it, of
// the title's line and of the back button under it.
func macPraise(l Mac, ink float32) (wrong []string) {
	praise := l.Praise.Room
	if praise.X != l.Staff.X {
		wrong = append(wrong, fmt.Sprintf(
			"the praise begins at %.1f, the staff at %.1f",
			praise.X, l.Staff.X))
	}
	air := middle(l.Staff) - ink - praise.Y - praise.Height
	if air < 5 {
		wrong = append(wrong, fmt.Sprintf(
			"%.1f between the praise and the staff", air))
	}
	// a page's title is the larger, and its button the lower
	esc := EscUnder(capShare * MacMenuTitle)
	if rl.CheckCollisionRecs(praise, esc) || praise.Y < 95 {
		wrong = append(wrong, fmt.Sprintf(
			"the praise, %v, is on the title or the button, %v",
			praise, esc))
	}
	return wrong
}

// Beside the circle of fifths, and on the tone ladder and the page of key
// signatures, the praise has its room over the staff too.
func TestMacPagesPraise(t *testing.T) {
	for _, w := range macWidths {
		circle, ladder := macAt(w, 0), macAt(w, 0)
		circle.Circle, circle.Beside = true, true
		ladder.Page = true
		signs := ladder
		signs.Beside = true
		for _, s := range []struct {
			name string
			in   MacIn
			ink  float32
		}{
			{"the circle", circle, notesInk},
			{"the ladder", ladder, notesInk},
			{"the signatures", signs, signsInk},
		} {
			for _, d := range macPraise(LayMac(s.in), s.ink) {
				t.Errorf("%v wide, %s: %s", w, s.name, d)
			}
		}
	}
}

// On a phone the tone ladder and the page of key signatures have the praise
// over the staff, under the header, and nothing under it is touched.
func TestPagesPraise(t *testing.T) {
	screens := map[string]Canvas{}
	for _, s := range uprightScreens {
		screens[s.name] = s.in(0, 0).Canvas
	}
	for _, w := range lyingWidths {
		screens[fmt.Sprint(w, " wide")] = lyingAt(w, 0).Canvas
	}
	for name, c := range screens {
		head := LayHeader(c, MenuPageHeader, false)
		top := head.Bottom()
		check := func(page string, praise, staff rl.Rectangle,
			ink, bottom float32) {
			ink *= staff.Height /
				(notation.BlockBottom - notation.BlockTop)
			from, to := middle(staff)-ink, middle(staff)+ink
			if praise.Y < top+5 || to > bottom+1 ||
				praise.Y+praise.Height > from-5 {
				t.Errorf("%s, %s: the praise from %.1f to "+
					"%.1f, the staff from %.1f to %.1f, "+
					"in %.1f to %.1f", name, page, praise.Y,
					praise.Y+praise.Height, from, to, top,
					bottom)
			}
		}
		l := LayLadderPhone(c)
		check("the ladder", l.Praise.Room, l.Staff, notesInk,
			l.Answers.Y)
		s := LaySignaturePhone(SignatureIn{Canvas: c,
			StaffW: PageStaffW})
		bottom := c.H - s.DockH
		if c.upright() {
			bottom = s.Circle.Room.Y
		}
		check("the signatures", s.Praise.Room, s.Staff, signsInk,
			bottom)
		t.Logf("%s: the ladder's staff %.2f, the signatures' %.2f, "+
			"the circle %.0f", name, l.Staff.Height/208,
			s.Staff.Height/208, min(s.Circle.Room.Width,
				s.Circle.Room.Height))
	}
}

// Names so long that eleven answers take three rows: the staff and the praise
// stand still all the same, and the piano gives way, but not to nothing.
func TestMacThreeRows(t *testing.T) {
	for _, w := range macWidths {
		first := LayMac(macAt(w, 2))
		in := macAt(w, 11)
		in.Widest = 600
		l := LayMac(in)
		if l.Staff != first.Staff || l.Praise != first.Praise {
			t.Errorf("%v wide: the staff at %v, not %v", w,
				l.Staff, first.Staff)
		}
		last := l.Choices[10]
		if end := last.Y + last.Height; l.PianoH < 110 ||
			end > macControlsY-look.ButtonGap+0.1 {
			t.Errorf("%v wide: the piano is %.0f tall, the "+
				"answers end at %.1f", w, l.PianoH, end)
		}
	}
}

// macMoved lists what is wrong with l, beside first, the same window with
// another question.
func macMoved(first, l Mac) []string {
	wrong := moved(part{"staff", first.Staff, l.Staff},
		part{"piano", first.PianoView, l.PianoView},
		part{"praise", first.Praise.Room, l.Praise.Room})
	wrong = append(wrong, macPraise(l, notesInk)...)
	last := l.Choices[len(l.Choices)-1]
	if end := last.Y + last.Height; end > macControlsY-look.ButtonGap+0.1 {
		wrong = append(wrong,
			fmt.Sprintf("the answers end at %.1f", end))
	}
	return wrong
}
