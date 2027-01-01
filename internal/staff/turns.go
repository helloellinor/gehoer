package staff

import (
	"gehoer/internal/layout"
	"gehoer/internal/notation"
)

// A phone's staff has one size, and your tones do not always have room beside
// the right ones on it. Then the two take turns (the user, 2026-12-31): each
// stands on the staff while it sounds, in the same columns, and the right one
// stays when all is played. Where nothing sounds they do so in silence.

// Turn is which tones stand on the staff after a wrong answer.
type Turn int

const (
	// SideBySide: the right ones and yours, all the time.
	SideBySide Turn = iota
	// RightTurn and YoursTurn: the ones, and not the others.
	RightTurn
	YoursTurn
)

// TakeTurns has yours and the right ones take turns, if they have no room
// beside each other on a staff v.Length long. yours tells whether yours are
// the ones that sound now, or whose silent turn it is.
func (v *View) TakeTurns(yours bool) {
	v.Turn = SideBySide
	if len(v.Yours) == 0 || v.together() || v.leastLength() <= v.Length {
		return
	}
	v.Turn = RightTurn
	if yours {
		v.Turn = YoursTurn
	}
}

// other is v with the other turn on the staff.
func (v View) other() View {
	if v.Turn == RightTurn {
		v.Turn = YoursTurn
	} else {
		v.Turn = RightTurn
	}
	return v
}

// Gather sets the columns so near together that n of them have room on a
// staff v.Length long. n is the most tones an answer of the lesson has, so
// the notes stand as they stood when the next question comes.
func (v *View) Gather(n int) {
	if n < 2 {
		return
	}
	room := v.Length - layout.StaffLead - leastTail -
		v.Engraver.GlyphWidth(notation.WholeNote)
	v.Traits.NoteGap = min(v.Traits.NoteGap, room/float32(n-1))
}
