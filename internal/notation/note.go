package notation

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// WholeNote is the head every note of the exercises has.
const WholeNote = "noteheadWhole"

// Note is a note as it is set on the staff. Its caller says what it is;
// SetColumn or SetBeside then says where it stands.
type Note struct {
	Pos  int // its staff position, for the clef in use
	Midi int // how high it sounds, in half steps: the order in a column
	// Accidental is the sign before it: "sharp", "flat", "natural",
	// "doublesharp", "doubleflat", or "" for none.
	Accidental string

	X     float32 // the left edge of the head
	Shift float32 // how much further left its accidental stands
	Color rl.Color

	Hidden bool // not to be drawn yet
	Given  bool // shown from the start, and not asked for
	Column int  // which column it stands in, in the order played
	Glow   Glow // light behind it for as long as it shows, or none
}

// Glow is a soft round light behind a note's head.
type Glow struct {
	Color rl.Color // in the middle; it fades to nothing at the edge
	Size  float32  // the radius, in widths of a head; 0 is no glow
}

// Notes sets the notes, each with the head given: every ledger line first,
// the lines through the heads last in each note's colour, then the heads,
// so no line crosses another note's head (Sak 179).
func (e *Engraver) Notes(buf *CommandBuffer, head string, notes []Note,
	y float32) {
	for _, through := range []bool{false, true} {
		for _, n := range notes {
			if !n.Hidden {
				e.Ledgers(buf, head, n.X, y, n.Pos, through,
					n.Color)
			}
		}
	}
	for _, n := range notes {
		if !n.Hidden {
			e.Head(buf, head, n.X, y, n.Pos, n.Accidental,
				n.Shift, n.Color)
		}
	}
}

// DrawGlow draws a glow behind the note, on a staff whose bottom line is
// at y. It goes straight to the screen: draw it before the buffer is
// executed, so the notes lie on top.
func DrawGlow(n Note, y, headWidth float32, g Glow) {
	outer := g.Color
	outer.A = 0
	rl.DrawCircleGradient(int32(n.X+headWidth/2), int32(PosY(y, n.Pos)),
		headWidth*g.Size, g.Color, outer)
}

// AccidentalWidth is how much room an accidental takes before its head: 0
// for none.
func (e *Engraver) AccidentalWidth(accidental string) float32 {
	name := accidentalGlyph(accidental)
	if name == "" {
		return 0
	}
	return e.GlyphWidth(name) + StaffSpacesToPixels(0.3)
}

// SetColumn stands notes one above the other at x, as a chord is set: from
// the top down, a note on or next to the one under it steps aside to the
// right, and accidentals zigzag in columns out of each other's way. The
// notes are put in order, the lowest first.
func SetColumn(col []Note, x, headWidth float32) []Note {
	slices.SortFunc(col, func(a, b Note) int { return a.Midi - b.Midi })
	accidentals := 0
	for _, n := range col {
		if n.Accidental != "" {
			accidentals++
		}
	}
	columns := 2
	if accidentals > 2 {
		columns = 3
	}
	aside := make([]bool, len(col))
	for i := 1; i < len(col); i++ {
		aside[i] = col[i].Pos-col[i-1].Pos <= 1 && !aside[i-1]
	}
	seen := 0
	for i := len(col) - 1; i >= 0; i-- {
		col[i].X = x
		if aside[i] {
			col[i].X += headWidth
			col[i].Shift = headWidth
		}
		if col[i].Accidental != "" {
			col[i].Shift += float32(seen%columns) *
				StaffSpacesToPixels(1.2)
			seen++
		}
	}
	return col
}

// SetBeside stands two notes that are to be compared side by side, when
// they are on the same line or a step apart. Stacked as in a chord, their
// accidentals would stand off before the other note; here the second
// comes just after the first, its accidental right before it. On the line
// of a sharp or flat, a plain second note gets a natural, for the sign
// before it would hold.
//
// It gives how far right of the first the second stands, for what comes
// after to move along; 0 when the notes were left alone, to be stacked
// (SetColumn).
func (e *Engraver) SetBeside(col []Note, x, headWidth float32) float32 {
	if len(col) != 2 {
		return 0
	}
	a, b := &col[0], &col[1]
	if d := b.Pos - a.Pos; d < -1 || d > 1 {
		return 0
	}
	if b.Pos == a.Pos && b.Accidental == "" && a.Accidental != "" {
		b.Accidental = "natural"
	}
	room := headWidth + e.AccidentalWidth(b.Accidental) +
		StaffSpacesToPixels(0.6)
	a.X, b.X = x, x+room
	return room
}
