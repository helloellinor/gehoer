package game

import (
	"math"
	"testing"

	"gehoer/internal/gamut"
	"gehoer/internal/notation"
)

// headW is how wide a head is in these tests, and so is every accidental:
// one staff space, 20 pixels.
const headW = 20

// staffGame is a game with a music font made up here, enough to set notes
// on a staff without a window.
func staffGame() *Game {
	glyphs := map[string]*notation.Glyph{}
	for _, name := range []string{"accidentalSharp", "accidentalFlat",
		"accidentalNatural", "accidentalDoubleSharp",
		"accidentalDoubleFlat"} {
		glyphs[name] = &notation.Glyph{Name: name,
			BBox: notation.GlyphBBox{NE: [2]float64{1, 1}}}
	}
	g := &Game{}
	g.Engraver = notation.NewEngraver(&notation.MusicFont{
		GlyphMap: glyphs})
	return g
}

// column is a column of notes, each a letter counted up from middle C and
// the sign before it.
func column(letters []int, signs ...string) []staffNote {
	col := make([]staffNote, len(letters))
	for i, l := range letters {
		d := gamut.MiddleC + l
		col[i].t = gamut.Tone{Diatonic: d, Midi: gamut.NaturalMidi(d)}
		if i < len(signs) {
			col[i].t.Accidental = signs[i]
		}
	}
	return col
}

func close32(a, b float32) bool {
	return math.Abs(float64(a-b)) < 0.01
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
		got := setColumn(column(c.letters), 100, headW)
		for i, n := range got {
			x, shift := float32(100), float32(0)
			if c.aside[i] {
				x, shift = 100+headW, headW
			}
			if !close32(n.x, x) || !close32(n.shift, shift) {
				t.Errorf("%s, note %d: x %v and shift %v, "+
					"want %v and %v", c.name, i, n.x,
					n.shift, x, shift)
			}
			if i > 0 && n.t.Midi < got[i-1].t.Midi {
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
		got := setColumn(column(c.letters, c.signs...), 100, headW)
		for i, n := range got {
			if !close32(n.shift, c.shift[i]) {
				t.Errorf("%s, note %d: shift %v, want %v",
					c.name, i, n.shift, c.shift[i])
			}
		}
	}
}

// An accidental takes its own width and 0.3 of a space (6 pixels) of air;
// a tone without one takes nothing.
func TestAccidentalWidth(t *testing.T) {
	g := staffGame()
	for sign, want := range map[string]float32{"": 0, "sharp": 26,
		"flat": 26, "natural": 26, "doublesharp": 26, "doubleflat": 26,
		"noSuchSign": 0} {
		got := g.accidentalWidth(gamut.Tone{Accidental: sign})
		if !close32(got, want) {
			t.Errorf("%q takes %v, want %v", sign, got, want)
		}
	}
}

// In a comparison, your note and the right one stand side by side when
// they are on the same line or a step apart. There is room for the first
// head, the second's accidental, and 0.6 of a space (12 pixels). On the
// line of a sharp or flat, a plain note gets a natural, and room for it.
func TestBesideRoom(t *testing.T) {
	g := staffGame()
	for _, c := range []struct {
		name    string
		letters []int
		signs   []string
		want    float32
	}{
		{"alone", []int{0}, nil, 0},
		{"a third", []int{0, 2}, nil, 0},
		{"a third down", []int{2, 0}, nil, 0},
		{"a step up", []int{0, 1}, nil, 32},
		{"a step down", []int{1, 0}, nil, 32},
		{"a step up, to a flat", []int{0, 1}, []string{"", "flat"}, 58},
		{"a step up, from a flat", []int{0, 1}, []string{"flat"}, 32},
		{"plain, then sharp", []int{0, 0}, []string{"", "sharp"}, 58},
		{"sharp, then plain", []int{0, 0}, []string{"sharp"}, 58},
		{"three notes", []int{0, 1, 2}, nil, 0},
	} {
		got := g.besideRoom(column(c.letters, c.signs...), headW)
		if !close32(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
