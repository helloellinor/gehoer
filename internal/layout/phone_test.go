package layout

import (
	"testing"

	"gehoer/internal/notation"
)

// lyingAt is a screen lying down, w wide, with n answers.
func lyingAt(w float32, n int) PhoneIn {
	return PhoneIn{
		Canvas:    Canvas{W: w, H: 800, Scale: 1, TextScale: 1.5},
		Choices:   n,
		StaffW:    PageStaffW,
		PianoRoom: 16,
	}
}

// The staff's end moves onto a line between two keys, but never up to the
// answers' panel: on some tablets the last barline touched it.
func TestStaffEndsClearOfThePanel(t *testing.T) {
	for w := float32(1000); w <= 1800; w += 10 {
		in := lyingAt(w, 4)
		l := LayPhone(in)
		zoom := l.Staff.Height /
			(notation.BlockBottom - notation.BlockTop)
		end := l.Staff.X + l.Staff.Width/2 +
			(in.StaffW+l.StaffSnap)/2*zoom
		if room := l.Panel.X - end; room < staffClear {
			t.Errorf("%v wide: %.1f to the panel", w, room)
		}
	}
}

// With many answers lying down, every button is wide enough for the name
// of an interval, and tall enough to tap.
func TestManyAnswersHaveRoom(t *testing.T) {
	for w := float32(1067); w <= 1800; w += 10 {
		for n := 9; n <= 12; n++ {
			l := LayPhone(lyingAt(w, n))
			b, least := l.Choices[0], float32(leastTap)
			if l.Head.TwoRows {
				least = tabletRow
			}
			if b.Width < narrowestAnswer || b.Height < least {
				t.Errorf("%v wide, %d: %.0f × %.0f",
					w, n, b.Width, b.Height)
			}
		}
	}
}
