package staff

import (
	"slices"

	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/notation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Which notes stand on the staff, and where.

// airAfterPair is the air after two notes set beside each other, in staff
// spaces.
const airAfterPair = 0.4

// Notes are the question's notes as they stand now, on a staff that begins
// at staffX, with the glow of those that sound.
func (v View) Notes(staffX float32) []notation.Note {
	notes, _, _ := v.notes(staffX)
	v.lightCompared(notes)
	return notes
}

// notes sets the question's notes on a staff that begins at staffX; firstX
// is the left edge of the first head.
//
// After a wrong answer your tones stand with the right ones: the right in
// green, yours in red, each pair in one column, so the staff shows where
// they part.
func (v View) notes(staffX float32) (out []notation.Note,
	firstX, headWidth float32) {
	headWidth = v.Engraver.GlyphWidth(notation.WholeNote)
	right := v.Round.InOrder(v.Question.Tones)
	yours := v.Round.InOrder(v.Yours)
	s := v.spread()
	if v.together() {
		firstX = staffX + chordLead + v.Inset
		return notation.SetColumn(v.chord(right, yours), firstX,
			headWidth), firstX, headWidth
	}
	firstX = staffX + s.lead
	return v.inTurn(right, yours, s, firstX, headWidth), firstX, headWidth
}

// inTurn sets tones that come one after the other, each in a column of its
// own from x on, as far apart as s says.
func (v View) inTurn(right, yours []gamut.Tone, s spread,
	x, headWidth float32) []notation.Note {
	var out []notation.Note
	// a degree: the column of the tone asked, where the way home is
	// flashed
	wayX := float32(-1)
	for i := range max(len(right), len(yours)) {
		if i == 1 && v.Traits.WayHome {
			wayX = x
		}
		col := v.column(right, yours, i)
		beside := v.Engraver.SetBeside(col, x, headWidth)
		if beside > 0 {
			// yours just after the right one; the notes after move
			// along
			out = append(out, col...)
			x += v.after(s, i) + beside +
				notation.StaffSpacesToPixels(airAfterPair)
			continue
		}
		out = append(out, notation.SetColumn(col, x, headWidth)...)
		x += v.after(s, i)
	}
	if v.Traits.WayHome && v.Revealed && wayX >= 0 {
		out = v.addWayHome(out, wayX, headWidth)
	}
	return out
}

// chord are the notes of a chord, all in one column: the right ones, and
// those of yours that are not among them.
func (v View) chord(right, yours []gamut.Tone) []notation.Note {
	var col []notation.Note
	for i, t := range right {
		col = append(col, v.asked(t, i, look.NoteRight))
	}
	for _, t := range yours {
		if !slices.Contains(right, t) {
			col = append(col, v.asked(t, 1, look.NoteWrong))
		}
	}
	return col
}

// column are the notes of column i, where the tones come one after the
// other: the right one, and yours where it is another; or when the two take
// turns, the one whose turn it is.
func (v View) column(right, yours []gamut.Tone, i int) []notation.Note {
	var col []notation.Note
	same := i < len(right) && i < len(yours) && yours[i] == right[i]
	if i < len(right) && (same || v.Turn != YoursTurn) {
		col = append(col, v.asked(right[i], i, look.NoteRight))
	}
	if i < len(yours) && !same && v.Turn != RightTurn {
		col = append(col, v.asked(yours[i], max(i, 1),
			look.NoteWrong))
	}
	for j := range col {
		col[j].Column = i
	}
	return col
}

// asked is tone number i of the question as a note, in colour c once the
// answer is given. The first is given, in the staff's own ink; the others
// are hidden until then, or gold if they are shown from the start.
func (v View) asked(t gamut.Tone, i int, c rl.Color) notation.Note {
	n := v.note(t)
	n.Color, n.Given = c, i == 0
	n.Hidden = i > 0 && !v.Revealed && !v.Round.Shown
	if n.Given {
		n.Color = look.StaffInk
	} else if v.Round.Shown && !v.Revealed {
		n.Color = look.NoteStar
	}
	return n
}

// note is a tone as a note, in the clef in use.
func (v View) note(t gamut.Tone) notation.Note {
	return notation.Note{Pos: v.pos(t), Midi: t.Midi,
		Accidental: t.Accidental}
}

// pos is a tone's place on the staff, in the clef in use.
func (v View) pos(t gamut.Tone) int {
	if v.Round.Bass {
		return gamut.StaffPos(t.Diatonic + gamut.BassShift)
	}
	return gamut.StaffPos(t.Diatonic)
}

// besideRoom is the room that notes set beside each other add to the
// staff (see inTurn).
func (v View) besideRoom() float32 {
	if len(v.Yours) == 0 || v.Engraver == nil {
		return 0
	}
	c := v.compared()
	return c.besideRoom(&v)
}

func (c *compared) besideRoom(v *View) float32 {
	room := float32(0)
	for i := range min(len(c.right), len(c.yours)) {
		a, b := c.at(c.right, i), c.at(c.yours, i)
		if d := b.Diatonic - a.Diatonic; *a == *b || d < -1 || d > 1 {
			continue // stacked (SetBeside)
		}
		pair := [2]notation.Note{v.note(*a), v.note(*b)}
		if r := v.Engraver.SetBeside(pair[:], 0, c.head); r > 0 {
			room += r + c.air
		}
	}
	return room
}
