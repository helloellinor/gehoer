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
