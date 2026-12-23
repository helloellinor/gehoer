package notation

import "testing"

// headW is how wide a head is in these tests, and so is every accidental:
// one staff space, 20 pixels.
const headW = 20

// column is a column of notes, each a letter counted up from the C on
// position 0, and the sign before it.
func column(letters []int, signs ...string) []Note {
	white := [...]int{0, 2, 4, 5, 7, 9, 11} // C to B, in half steps
	col := make([]Note, len(letters))
	for i, l := range letters {
		col[i] = Note{Pos: l, Midi: 60 + white[l]}
		if i < len(signs) {
			col[i].Accidental = signs[i]
		}
	}
	return col
}

// Two heads a step apart do not fit one above the other: the upper one
// steps aside to the right, by its own width. In a row of steps every
// other note does. Its accidental stays left of the whole column.
func TestColumnOfSeconds(t *testing.T) {
	for _, c := range []struct {
		name    string
		letters []int
		aside   []bool // from the lowest note up
	}{
		{"one note", []int{0}, []bool{false}},
		{"a third", []int{0, 2}, []bool{false, false}},
		{"a second", []int{0, 1}, []bool{false, true}},
		{"a second, from the top", []int{1, 0}, []bool{false, true}},
		{"the same line", []int{3, 3}, []bool{false, true}},
		{"three steps", []int{0, 1, 2}, []bool{false, true, false}},
		{"a second over a third", []int{0, 2, 3},
			[]bool{false, false, true}},
	} {
		got := SetColumn(column(c.letters), 100, headW)
		for i, n := range got {
			x, shift := float32(100), float32(0)
			if c.aside[i] {
				x, shift = 100+headW, headW
			}
			if !near(n.X, x) || !near(n.Shift, shift) {
				t.Errorf("%s, note %d: x %v and shift %v, "+
					"want %v and %v", c.name, i, n.X,
					n.Shift, x, shift)
			}
			if i > 0 && n.Midi < got[i-1].Midi {
				t.Errorf("%s: note %d is under the one before",
					c.name, i)
			}
		}
	}
}

// Accidentals in a column stand out of each other's way: from the top
// down, each further left than the one before, 1.2 spaces (24 pixels) at
// a time. Two take turns between two places, three or more between three.
func TestAccidentalsInAColumn(t *testing.T) {
	const s = "sharp"
	for _, c := range []struct {
		name    string
		letters []int
		signs   []string
		shift   []float32 // from the lowest note up
	}{
		{"none", []int{0, 2, 4}, nil, []float32{0, 0, 0}},
		{"one", []int{0, 2, 4}, []string{"", s}, []float32{0, 0, 0}},
		{"two", []int{0, 2, 4}, []string{s, "", s},
			[]float32{24, 0, 0}},
		{"three", []int{0, 2, 4}, []string{s, s, s},
			[]float32{48, 24, 0}},
		{"four", []int{0, 2, 4, 6}, []string{s, s, s, s},
			[]float32{0, 48, 24, 0}},
		{"two, a second apart", []int{0, 1}, []string{s, s},
			[]float32{24, headW}},
	} {
		got := SetColumn(column(c.letters, c.signs...), 100, headW)
		for i, n := range got {
			if !near(n.Shift, c.shift[i]) {
				t.Errorf("%s, note %d: shift %v, want %v",
					c.name, i, n.Shift, c.shift[i])
			}
		}
	}
}

// An accidental takes its own width and 0.3 of a space (6 pixels) of air;
// a note without one takes nothing.
func TestAccidentalWidth(t *testing.T) {
	e := newTestEngraver()
	for sign, want := range map[string]float32{"": 0, "sharp": 26,
		"flat": 26, "natural": 26, "doublesharp": 26, "doubleflat": 26,
		"noSuchSign": 0} {
		if got := e.AccidentalWidth(sign); !near(got, want) {
			t.Errorf("%q takes %v, want %v", sign, got, want)
		}
	}
}

// In a comparison, your note and the right one stand side by side when
// they are on the same line or a step apart. There is room for the first
// head, the second's accidental, and 0.6 of a space (12 pixels). On the
// line of a sharp or flat, a plain note gets a natural, and room for it.
func TestSetBeside(t *testing.T) {
	e := newTestEngraver()
	for _, c := range []struct {
		name    string
		letters []int
		signs   []string
		want    float32
		sign    string // the second note's, afterwards
	}{
		{"alone", []int{0}, nil, 0, ""},
		{"a third", []int{0, 2}, nil, 0, ""},
		{"a third down", []int{2, 0}, nil, 0, ""},
		{"a step up", []int{0, 1}, nil, 32, ""},
		{"a step down", []int{1, 0}, nil, 32, ""},
		{"a step up, to a flat", []int{0, 1}, []string{"", "flat"},
			58, "flat"},
		{"a step up, from a flat", []int{0, 1}, []string{"flat"},
			32, ""},
		{"plain, then sharp", []int{0, 0}, []string{"", "sharp"},
			58, "sharp"},
		{"sharp, then plain", []int{0, 0}, []string{"sharp"},
			58, "natural"},
		{"three notes", []int{0, 1, 2}, nil, 0, ""},
	} {
		col := column(c.letters, c.signs...)
		got := e.SetBeside(col, 100, headW)
		if !near(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
		if len(col) > 1 && col[1].Accidental != c.sign {
			t.Errorf("%s: the second has the sign %q, want %q",
				c.name, col[1].Accidental, c.sign)
		}
		first, second := float32(0), float32(0) // left alone
		if c.want > 0 {
			first, second = 100, 100+c.want
		}
		if col[0].X != first ||
			len(col) > 1 && !near(col[1].X, second) {
			t.Errorf("%s: the notes stand at %v", c.name, col)
		}
	}
}

// A hidden note is not drawn, nor its ledger lines, and every ledger line
// is drawn before the first head.
func TestNotes(t *testing.T) {
	notes := []Note{
		{Pos: -2, X: 50, Color: black},
		{Pos: -2, X: 150, Color: black, Hidden: true},
		{Pos: 10, X: 250, Color: black, Accidental: "sharp"},
	}
	got := drawn(func(e *Engraver, b *CommandBuffer) {
		e.Notes(b, "noteheadWhole", notes, bottom)
	})
	if len(got.lines) != 2 {
		t.Errorf("%d ledger lines, want one for each note shown",
			len(got.lines))
	}
	heads, signs := 0, 0
	for _, g := range got.glyphs {
		switch g.r {
		case 'w':
			heads++
		case '#':
			signs++
		}
		if near(g.x, 150) {
			t.Error("the hidden note is drawn")
		}
	}
	if heads != 2 || signs != 1 {
		t.Errorf("%d heads and %d sharps, want 2 and 1", heads, signs)
	}
}
