package layout

import (
	"testing"

	"gehoer/internal/look"
	"gehoer/internal/piano"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// macWidths are how wide the Mac's canvas is, 800 high: a small window and
// one as it opens (the canvas is no narrower), a MacBook's full screen, a
// screen of 16 to 9, and two wider ones.
var macWidths = []float32{1200, 1280, 1422, 1896, 2400}

// macIn is what the Mac's exercise is laid out from, w wide.
func macIn(w float32, n int) MacIn {
	return MacIn{Canvas: Canvas{W: w, H: ScreenHeightMac, Scale: 1,
		TextScale: 1}, Choices: n, StaffW: PageStaffW, Title: 49,
		PianoRoom: 24, PianoH: 190, PianoBreadth: 0.85}
}

// The staff has one place however many answers there are, and the piano has
// too, as long as they take no more than two rows; it is then as tall as it
// is ever made. With three rows it gives way, and the staff does not.
func TestMacStandsStill(t *testing.T) {
	for _, w := range macWidths {
		first := LayMac(macIn(w, 1))
		if first.PianoH != 190 {
			t.Errorf("%.0f wide: the piano is %.1f tall", w,
				first.PianoH)
		}
		for n := 1; n <= mostAnswers; n++ {
			for _, name := range []float32{100, 1000} {
				in := macIn(w, n)
				in.Widest = name
				l := LayMac(in)
				if l.Staff != first.Staff {
					t.Errorf("%.0f wide, %d answers: the "+
						"staff at %v, not %v", w, n,
						l.Staff, first.Staff)
				}
				two := n <= 2*l.Cols
				if two && l.PianoView != first.PianoView {
					t.Errorf("%.0f wide, %d answers: the "+
						"piano at %v, not %v", w, n,
						l.PianoView, first.PianoView)
				}
				macInTurn(t, l)
			}
		}
	}
}

// The words that flash stand at the left of a staff no longer than a chord's
// longest, in one place in a window, clear of it and of the back button. On a
// page of its own the staff stands in the middle, as a longer one does.
func TestWordsBesideStaff(t *testing.T) {
	const chord, scale = 580, 1001
	for _, w := range macWidths {
		first := LayMac(macIn(w, 4))
		for _, long := range []float32{PageStaffW, chord} {
			in := macIn(w, 4)
			in.StaffW = long
			l := LayMac(in)
			r := l.Words.Room
			if !l.WordsBeside || l.Words != first.Words ||
				l.Staff.X != first.Staff.X {
				t.Errorf("%.0f wide, a staff of %.0f: the words "+
					"at %v, the staff at %v", w, long, r,
					l.Staff)
			}
			if r.X < look.Margin || r.X+r.Width > l.Staff.X ||
				l.Staff.X+long > w-look.Margin {
				t.Errorf("%.0f wide: the words at %v and the "+
					"staff at %v", w, r, l.Staff)
			}
			if esc := EscUnder(33); rl.CheckCollisionRecs(r, esc) {
				t.Errorf("%.0f wide: the words at %v, the back "+
					"button at %v", w, r, esc)
			}
		}
		page := macIn(w, 4)
		page.Page = true
		if l := LayMac(page); l.WordsBeside ||
			l.Staff.X != (w-PageStaffW)/2 {
			t.Errorf("%.0f wide: a page's staff at %v", w, l.Staff)
		}
		steps := LayScaleStepsMac(ScaleStepsIn{Canvas: page.Canvas,
			StaffW: PageStaffW, Title: page.Title})
		if steps.Staff.X != (w-PageStaffW)/2 {
			t.Errorf("%.0f wide: neste steg's staff at %v", w,
				steps.Staff)
		}
	}
	in := macIn(macWidths[0], 11)
	in.StaffW = scale
	if l := LayMac(in); l.WordsBeside || l.Words.Room.Y < middle(l.Staff) {
		t.Errorf("a scale's words at %v, the staff at %v", l.Words.Room,
			l.Staff)
	}
}

// macInTurn tells which of the Mac's parts do not stand clear of the one
// over them.
func macInTurn(t *testing.T, l Mac) {
	t.Helper()
	keys := piano.Drawn(l.PianoView)
	under := keys.Y + keys.Height
	if keys.Y < l.Staff.Y+l.Staff.Height+10 {
		t.Errorf("the piano at %v is on the staff, %v", keys, l.Staff)
	}
	for _, b := range l.Choices {
		if b.Y < under+10 || b.Y+b.Height > l.Next.Y-10 {
			t.Errorf("an answer at %v, the piano down to %.1f and "+
				"the controls from %.1f", b, under, l.Next.Y)
		}
	}
}

// ringEnds is how far left and right the circle's discs reach.
func ringEnds(c Circle) (left, right float32) {
	left, right = c.Spots[0][0].X, 0
	for _, r := range c.Spots[0] {
		left, right = min(left, r.X), max(right, r.X+r.Width)
	}
	return left, right
}

// A staff and the circle beside it have the same air at each side and
// between them, up to mostBeside, and beyond that the two stand in the middle
// of the window; in the circle's lessons and on the page of key signatures.
func TestCircleBesideStaff(t *testing.T) {
	for _, w := range macWidths {
		in := macIn(w, 6)
		in.Beside = true
		page := LayMac(in)
		sign := LaySignatureMac(SignatureIn{Canvas: in.Canvas,
			StaffW: in.StaffW, Staff: page.Staff})
		in.Circle = true
		lesson := LayMac(in)
		for _, c := range []struct {
			name   string
			staff  rl.Rectangle
			circle Circle
		}{{"a lesson", lesson.Staff, lesson.Circle},
			{"the signatures", page.Staff, sign.Circle}} {
			left, right := ringEnds(c.circle)
			before := c.staff.X
			between := left - (c.staff.X + c.staff.Width)
			after := w - right
			t.Logf("%.0f wide, %s: %.0f, %.0f, %.0f; the circle "+
				"%.0f", w, c.name, before, between, after,
				right-left)
			if d := before - after; d > 0.1 || d < -0.1 {
				t.Errorf("%.0f wide, %s: %.1f at the left and "+
					"%.1f at the right", w, c.name, before,
					after)
			}
			want := min(before, mostBeside)
			if d := between - want; d > 0.1 || d < -0.1 ||
				between < look.Pad {
				t.Errorf("%.0f wide, %s: %.1f between, want "+
					"%.1f", w, c.name, between, want)
			}
			// the staff's lines level with the circle's middle
			_, y, _ := c.circle.Middle()
			if d := middle(c.staff) - y; d > 0.1 || d < -0.1 {
				t.Errorf("%.0f wide, %s: the staff is %.1f "+
					"lower than the circle", w, c.name, d)
			}
		}
	}
}
