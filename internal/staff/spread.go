package staff

import (
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/notation"
)

// How the notes share the staff's length.
//
// The staff keeps its length when yours come beside the right ones after a
// wrong answer, and the columns draw nearer together. On a phone a longer
// staff is a smaller one, for its room is as wide as before; on the Mac it
// stands in the middle, and a longer one begins farther to the left. Where
// they have no room however near they stand, the two take turns on a phone
// (turns.go).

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

// columns is how many columns of notes there are, one after the other.
func (v View) columns() int {
	return max(len(v.Question.Tones), len(v.Yours))
}

// spread works out where the notes stand on a staff v.Length long.
func (v View) spread() spread {
	s := spread{lead: layout.StaffLead + v.Inset,
		gap: v.Traits.NoteGap}
	if v.Length <= 0 || len(v.Yours) == 0 || v.Turn != SideBySide ||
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
	c := v.compared()
	return s.gap - (s.gap-c.leastAfter(&v, i))*s.squeeze
}

// leastLength is the shortest staff the question can stand on once your
// tones are beside the right ones.
func (v View) leastLength() float32 {
	c := v.compared()
	length := leastLead + leastTail + c.besideRoom(&v) + c.head
	for i := range v.columns() - 1 {
		length += c.leastAfter(&v, i)
	}
	return length
}

// compared is the right tones and yours, with the measures their room is
// worked out from. They are looked up once for a question, and the tones are
// not copied to be turned (quiz's InOrder): before a run thousands are
// measured (game's stafflength.go), and a slow computer is to do it in no
// time.
type compared struct {
	right, yours []gamut.Tone
	falling      bool    // the last tone comes first
	head, air    float32 // a note's head, and the air after a pair
}

func (v *View) compared() compared {
	return compared{right: v.Question.Tones, yours: v.Yours,
		falling: v.Round.Style == drill.StyleDown,
		head:    v.Engraver.GlyphWidth(notation.WholeNote),
		air:     notation.StaffSpacesToPixels(airAfterPair)}
}

// at is the tone that comes as number i.
func (c *compared) at(tones []gamut.Tone, i int) *gamut.Tone {
	if c.falling {
		i = len(tones) - 1 - i
	}
	return &tones[i]
}

// ledgered reports whether a tone in column i stands on ledger lines.
func (c *compared) ledgered(v *View, i int) bool {
	return i < len(c.right) &&
		notation.Ledgered(v.pos(*c.at(c.right, i))) ||
		i < len(c.yours) &&
			notation.Ledgered(v.pos(*c.at(c.yours, i)))
}

// leastAfter is the least room from a head in column i to one in the next:
// the head, a little air, and the next one's accidentals. On a phone it is a
// little more after one with ledger lines, which else would meet the next
// one's, or its sign; the Mac's staff is as it was.
func (c *compared) leastAfter(v *View, i int) float32 {
	room := c.head + c.air
	if look.Touch && c.ledgered(v, i) {
		room = c.head +
			max(c.air, v.Engraver.LedgerAir(c.ledgered(v, i+1)))
	}
	sign := func(tones []gamut.Tone) float32 {
		if i+1 >= len(tones) {
			return 0
		}
		a := c.at(tones, i+1).Accidental
		if a == "" {
			return 0
		}
		return v.Engraver.AccidentalWidth(a)
	}
	room += sign(c.right)
	if i+1 < len(c.right) && i+1 < len(c.yours) {
		right, yours := c.at(c.right, i+1), c.at(c.yours, i+1)
		d := yours.Diatonic - right.Diatonic
		if *yours == *right || d >= -1 && d <= 1 {
			// one note, or yours after the right one with its sign
			// between them (besideRoom)
			return room
		}
	}
	return room + sign(c.yours)
}
