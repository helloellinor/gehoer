package staff

import (
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/notation"
)

// How the notes share the staff's length.
//
// The staff keeps its length when yours come beside the right ones after a
// wrong answer, and the columns draw nearer together. Upright a longer staff
// is a smaller one, for it is as wide as the screen; on the Mac it stands in
// the middle, and a longer one begins farther to the left. Only on a phone
// lying down does it grow.

// spread is where the notes stand along the staff.
type spread struct {
	lead float32 // from the staff's left end to the first note
	gap  float32 // from one column to the next
	// squeeze is how much of the air that can be spared is taken, 0 to
	// 1: at 1 each column stands as near the one before it as it may.
	squeeze float32
}

// chordLead is how far from the staff's left end tones in one column
// stand.
const chordLead = 250

// The least room for the clef before the first note, and after the head of
// the last one, for the band round it.
const leastLead, leastTail = 112, 24

// oneLength reports whether the staff keeps its length when yours come.
func oneLength() bool { return !look.Touch || look.Portrait() }

// columns is how many columns of notes there are, one after the other.
func (v View) columns() int {
	return max(len(v.Question.Tones), len(v.Yours))
}

// spread works out where the notes stand on a staff v.Length long.
func (v View) spread() spread {
	s := spread{lead: layout.StaffLead + v.Inset,
		gap: v.Traits.NoteGap}
	if !oneLength() || v.Length <= 0 || len(v.Yours) == 0 ||
		v.together() || v.Engraver == nil {
		return s
	}
	// yours beside the right ones: what the staff is too short by is
	// taken from the air
	n := float32(v.columns())
	least := v.leastLength()
	end := s.lead + (n-1)*s.gap + v.besideRoom() + leastTail +
		v.Engraver.GlyphWidth(notation.WholeNote)
	if spare := end - least; end > v.Length && spare > 0 {
		s.squeeze = min(1, (end-v.Length)/spare)
	}
	s.lead -= (s.lead - leastLead) * s.squeeze
	return s
}

// after is how far from column i the next one stands, but for the room a
// pair in it takes.
func (v View) after(s spread, i int) float32 {
	if s.squeeze == 0 {
		return s.gap
	}
	return s.gap - (s.gap-v.leastAfter(i))*s.squeeze
}

// leastLength is the shortest staff the question can stand on once your
// tones are beside the right ones.
func (v View) leastLength() float32 {
	length := leastLead + leastTail + v.besideRoom() +
		v.Engraver.GlyphWidth(notation.WholeNote)
	for i := range v.columns() - 1 {
		length += v.leastAfter(i)
	}
	return length
}

// leastAfter is the least room from a head in column i to one in the next:
// the head, a little air, and the next one's accidentals.
func (v View) leastAfter(i int) float32 {
	room := v.Engraver.GlyphWidth(notation.WholeNote) +
		notation.StaffSpacesToPixels(airAfterPair)
	right := v.Round.InOrder(v.Question.Tones)
	yours := v.Round.InOrder(v.Yours)
	sign := func(tones []gamut.Tone) float32 {
		if i+1 >= len(tones) {
			return 0
		}
		return v.Engraver.AccidentalWidth(tones[i+1].Accidental)
	}
	room += sign(right)
	if i+1 < len(right) && i+1 < len(yours) {
		d := yours[i+1].Diatonic - right[i+1].Diatonic
		if yours[i+1] == right[i+1] || d >= -1 && d <= 1 {
			// one note, or yours after the right one with its sign
			// between them (besideRoom)
			return room
		}
	}
	return room + sign(yours)
}
