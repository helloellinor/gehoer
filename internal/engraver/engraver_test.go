package engraver

import (
	"math"
	"testing"

	"gehoer/internal/musicfont"
	"gehoer/internal/renderer"
	"gehoer/internal/units"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// In these tests the bottom staff line lies at y = 100 and a staff space
// is 20 pixels, so the five lines lie at 100, 80, 60, 40 and 20. y grows
// downwards on the screen: a higher note has a smaller y.
const bottom = 100

var black = rl.Color{A: 255}

// drawnLine is a line as the engraver asked for it.
type drawnLine struct {
	from, to renderer.Vector2
	thick    float32
	colour   renderer.Color
}

// drawnGlyph is a glyph as the engraver asked for it, with the y of its
// baseline, which is where the glyph sits on the staff.
type drawnGlyph struct {
	r           rune
	x, baseline float32
	size        float32 // raylib's: the height of the font's line
	colour      renderer.Color
}

// recorder is a Renderer that draws nothing and notes what it was asked
// for, so a test can look at the music without a window.
type recorder struct {
	renderer.Renderer // the calls the engraver does not make
	lines             []drawnLine
	glyphs            []drawnGlyph
}

func (r *recorder) DrawLine(a, b renderer.Vector2, thick float32,
	c renderer.Color) {
	r.lines = append(r.lines, drawnLine{a, b, thick, c})
}

func (r *recorder) DrawGlyph(_ rl.Font, g rune, at renderer.Vector2,
	size float32, c renderer.Color) {
	// raylib is given the top of the line; the baseline is its middle
	r.glyphs = append(r.glyphs,
		drawnGlyph{g, at.X, at.Y + size/2, size, c})
}

// newTestEngraver has a music font made up here, with round measures: a
// head is one space wide (20 pixels), and a ledger line reaches a quarter
// of a space (5 pixels) past it on both sides.
func newTestEngraver() *Engraver {
	head := musicfont.GlyphBBox{NE: [2]float64{1, 0.5}}
	stems := map[string][2]float64{
		"stemUpSE": {1, 0.125}, "stemDownNW": {0, -0.125}}
	glyphs := map[string]*musicfont.Glyph{}
	for name, r := range map[string]rune{"noteheadBlack": 'n',
		"noteheadHalf": 'h', "noteheadWhole": 'w',
		"accidentalSharp": '#', "accidentalFlat": 'b',
		"accidentalNatural": '=', "accidentalDoubleSharp": 'x',
		"accidentalDoubleFlat": 'B',
		"gClef":                'G', "fClef": 'F', "cClef": 'C'} {
		glyphs[name] = &musicfont.Glyph{Name: name, Codepoint: r,
			BBox: head, Anchors: stems}
	}
	return NewEngraver(&musicfont.MusicFont{GlyphMap: glyphs,
		EngravingDefaults: &musicfont.EngravingDefaults{
			StaffLineThickness: 0.1, ThinBarlineThickness: 0.2,
			LegerLineThickness: 0.15, LegerLineExtension: 0.25,
			StemThickness: 0.1}})
}

// drawn is what draw asked the renderer for.
func drawn(draw func(e *Engraver, b *renderer.CommandBuffer)) recorder {
	b := renderer.NewCommandBuffer()
	draw(newTestEngraver(), b)
	var r recorder
	b.Execute(&r)
	return r
}

// note is a note at staff position pos, its left edge at x = 50, drawn as
// the game draws one: its ledger lines first, and its head on them.
func note(head string, pos int, accidental string,
	shift float32) recorder {
	return drawn(func(e *Engraver, b *renderer.CommandBuffer) {
		e.Ledgers(b, head, 50, bottom, pos, false, black)
		e.Ledgers(b, head, 50, bottom, pos, true, black)
		e.Head(b, head, 50, bottom, pos, accidental, shift, black)
	})
}

// split parts a note's lines in the ledger lines, which lie flat, and the
// stems, which stand upright.
func split(r recorder) (ledgers, stems []drawnLine) {
	for _, l := range r.lines {
		if l.from.Y == l.to.Y {
			ledgers = append(ledgers, l)
		} else {
			stems = append(stems, l)
		}
	}
	return ledgers, stems
}

func near(a, b float32) bool { return math.Abs(float64(a-b)) < 0.01 }

// lineAt tells whether one of the lines lies at y.
func lineAt(lines []drawnLine, y float32) bool {
	for _, l := range lines {
		if near(l.from.Y, y) {
			return true
		}
	}
	return false
}

// A staff position is a step in the scale: each step up moves a note half
// a staff space up, from the bottom line (0) to the top line (8).
func TestPosY(t *testing.T) {
	if units.StaffSpacePx != 20 {
		t.Fatalf("a staff space is %v pixels; these tests need 20",
			units.StaffSpacePx)
	}
	for pos, want := range map[int]float32{
		0: 100, 1: 90, 8: 20, -2: 120, 10: 0} {
		if got := PosY(bottom, pos); !near(got, want) {
			t.Errorf("position %d: y = %v, want %v",
				pos, got, want)
		}
	}
}

// A note outside the staff has a ledger line for each line it is past, so
// it can be read; one just above or below the staff has none.
func TestLedgerLines(t *testing.T) {
	for _, c := range []struct {
		pos  int
		want []float32 // where the ledger lines lie
	}{
		{4, nil},                  // the middle line
		{-1, nil},                 // hangs under the bottom line
		{9, nil},                  // sits on the top line
		{-2, []float32{120}},      // middle C in the G clef
		{-4, []float32{120, 140}}, // two lines below
		{10, []float32{0}},        // the first line above
		{11, []float32{0}},        // sits on that line
		{12, []float32{0, -20}},   // two lines above
	} {
		got, _ := split(note("noteheadBlack", c.pos, "", 0))
		if len(got) != len(c.want) {
			t.Errorf("position %d: %d ledger lines, want %d",
				c.pos, len(got), len(c.want))
		}
		for _, y := range c.want {
			if !lineAt(got, y) {
				t.Errorf("position %d: none at y = %v",
					c.pos, y)
			}
		}
		// the head goes from 50 to 70, a line past it on both sides
		for _, l := range got {
			if !near(l.from.X, 45) || !near(l.to.X, 75) {
				t.Errorf("position %d: x %v to %v",
					c.pos, l.from.X, l.to.X)
			}
		}
	}
}

// Ledgers draws in two rounds, so that in a chord no line crosses another
// note's head: first the lines a head does not lie on, then, in the
// head's own colour, the one straight through it.
func TestLedgersInTwoRounds(t *testing.T) {
	round := func(through bool) []drawnLine {
		return drawn(func(e *Engraver, b *renderer.CommandBuffer) {
			e.Ledgers(b, "noteheadBlack", 50, bottom, -4,
				through, black)
		}).lines
	}
	if l := round(false); len(l) != 1 || !lineAt(l, 120) {
		t.Errorf("beside the head: %v, want one line at 120", l)
	}
	if l := round(true); len(l) != 1 || !lineAt(l, 140) {
		t.Errorf("through the head: %v, want one line at 140", l)
	}
}

// A note below the middle line has its stem up, on the right of the head;
// from the middle line on it goes down, on the left. A stem is three and
// a half spaces, 70 pixels.
func TestStem(t *testing.T) {
	for _, c := range []struct {
		pos int
		end float32 // where the stem's far end is, from the note
		x   float32 // the stem's middle, inside the head's edge
	}{
		{0, -70, 69}, {3, -70, 69}, {4, 70, 51}, {8, 70, 51},
	} {
		_, stems := split(note("noteheadBlack", c.pos, "", 0))
		if len(stems) != 1 {
			t.Errorf("position %d: %d stems", c.pos, len(stems))
			continue
		}
		s := stems[0]
		if got := s.to.Y - PosY(bottom, c.pos); !near(got, c.end) {
			t.Errorf("position %d: ends %v from the note, not %v",
				c.pos, got, c.end)
		}
		if !near(s.from.X, c.x) || !near(s.to.X, c.x) {
			t.Errorf("position %d: x is %v and %v, want %v",
				c.pos, s.from.X, s.to.X, c.x)
		}
	}
}

// A whole note has no stem.
func TestWholeNoteHasNoStem(t *testing.T) {
	r := note("noteheadWhole", 2, "", 0)
	if len(r.glyphs) != 1 || r.glyphs[0].r != 'w' {
		t.Errorf("glyphs %v, want the head alone", r.glyphs)
	}
	if len(r.lines) != 0 {
		t.Errorf("a whole note on the staff has lines: %v", r.lines)
	}
}

// An accidental stands left of its note, at the same height, clear of the
// head. accidentalShift moves it further left, past another head.
func TestAccidental(t *testing.T) {
	x := func(shift float32) float32 {
		r := note("noteheadBlack", 4, "sharp", shift)
		if len(r.glyphs) != 2 || r.glyphs[0].r != 'n' ||
			r.glyphs[1].r != '#' {
			t.Fatalf("glyphs %v, want head and sharp", r.glyphs)
		}
		head, sharp := r.glyphs[0], r.glyphs[1]
		if !near(sharp.baseline, head.baseline) {
			t.Errorf("the sharp is at y = %v, its note at %v",
				sharp.baseline, head.baseline)
		}
		return sharp.x
	}
	if right := x(0) + 20; right >= 50 { // the sharp is 20 wide
		t.Errorf("the sharp ends at %v, over the head at 50", right)
	}
	if moved := x(0) - x(15); !near(moved, 15) {
		t.Errorf("a shift of 15 moved the sharp %v", moved)
	}
	if r := note("noteheadBlack", 4, "", 0); len(r.glyphs) != 1 {
		t.Errorf("without an accidental: glyphs %v", r.glyphs)
	}
}

// A clef names a tone by the line it sits on: the G clef the second line
// from below, the F clef the fourth, the C clef the middle one. On the
// wrong line, every note after it would be read wrong.
func TestClefLines(t *testing.T) {
	for name, want := range map[string]float32{
		"gClef": 80, "cClef": 60, "fClef": 40} {
		r := drawn(func(e *Engraver, b *renderer.CommandBuffer) {
			e.Clef(b, name, 0, bottom, black)
		})
		if len(r.glyphs) != 1 ||
			!near(r.glyphs[0].baseline, want) {
			t.Errorf("%s: %v, want it on the line at %v",
				name, r.glyphs, want)
		}
	}
}

// A staff is five lines, a space apart. StaffLines counts them from
// below, so a colour lands on the line that was meant.
func TestStaffLines(t *testing.T) {
	numbered := func(line int) rl.Color {
		return rl.Color{R: uint8(line), A: 255}
	}
	lines := drawn(func(e *Engraver, b *renderer.CommandBuffer) {
		e.StaffLines(b, 10, bottom, 300, numbered)
	}).lines
	if len(lines) != 5 {
		t.Fatalf("%d lines, want 5", len(lines))
	}
	for i, y := range []float32{100, 80, 60, 40, 20} {
		from := renderer.Vector2{X: 10, Y: y}
		to := renderer.Vector2{X: 310, Y: y}
		if l := lines[i]; l.from != from || l.to != to {
			t.Errorf("line %d: %v to %v, want %v to %v",
				i, l.from, l.to, from, to)
		}
		if got := int(lines[i].colour.R); got != i {
			t.Errorf("the line at y = %v has colour %d, want %d",
				y, got, i)
		}
	}
}

// A barline reaches from the top line to the bottom line, and over the
// thickness of both.
func TestBarlineCoversTheStaff(t *testing.T) {
	l := drawn(func(e *Engraver, b *renderer.CommandBuffer) {
		e.Barline(b, 200, bottom, black)
	}).lines
	if len(l) != 1 {
		t.Fatalf("%d lines, want 1", len(l))
	}
	if !near(l[0].from.Y, 19) || !near(l[0].to.Y, 101) {
		t.Errorf("the barline goes from y = %v to %v, want 19 to 101",
			l[0].from.Y, l[0].to.Y)
	}
}

// Each kind of line has the thickness the font asks for, from staff spaces
// to pixels: a tenth of a space is 2.
func TestLineThickness(t *testing.T) {
	same := func(int) rl.Color { return black }
	ledgers, stems := split(note("noteheadBlack", -4, "", 0))
	for _, c := range []struct {
		name  string
		lines []drawnLine
		n     int
		want  float32
	}{
		{"staff line", drawn(func(e *Engraver,
			b *renderer.CommandBuffer) {
			e.StaffLines(b, 0, bottom, 300, same)
		}).lines, 5, 2},
		{"barline", drawn(func(e *Engraver,
			b *renderer.CommandBuffer) {
			e.Barline(b, 0, bottom, black)
		}).lines, 1, 4},
		{"ledger line", ledgers, 2, 3},
		{"stem", stems, 1, 2},
	} {
		if len(c.lines) != c.n {
			t.Errorf("%s: %d drawn, want %d", c.name,
				len(c.lines), c.n)
		}
		for _, l := range c.lines {
			if !near(l.thick, c.want) {
				t.Errorf("%s: %v thick, want %v", c.name,
					l.thick, c.want)
			}
		}
	}
}

// Every part of a note is drawn in the colour asked for: head,
// accidental, stem and ledger lines. The four numbers differ, so two that
// changed places would show.
func TestNoteInItsColour(t *testing.T) {
	r := drawn(func(e *Engraver, b *renderer.CommandBuffer) {
		c := rl.Color{R: 1, G: 2, B: 3, A: 4}
		e.Ledgers(b, "noteheadBlack", 50, bottom, -4, false, c)
		e.Ledgers(b, "noteheadBlack", 50, bottom, -4, true, c)
		e.Head(b, "noteheadBlack", 50, bottom, -4, "sharp", 0, c)
	})
	want := renderer.Color{R: 1, G: 2, B: 3, A: 4}
	if len(r.lines) != 3 || len(r.glyphs) != 2 {
		t.Fatalf("%d lines and %d glyphs, want 3 and 2",
			len(r.lines), len(r.glyphs))
	}
	for _, l := range r.lines {
		if l.colour != want {
			t.Errorf("a line is %v, want %v", l.colour, want)
		}
	}
	for _, g := range r.glyphs {
		if g.colour != want {
			t.Errorf("%q is %v, want %v", g.r, g.colour, want)
		}
	}
}

// The game's words for the accidentals each give their own sign.
func TestEveryAccidental(t *testing.T) {
	for word, want := range map[string]rune{"sharp": '#', "flat": 'b',
		"natural": '=', "doublesharp": 'x', "doubleflat": 'B'} {
		g := note("noteheadBlack", 4, word, 0).glyphs
		if len(g) != 2 || g[1].r != want {
			t.Errorf("%s: %v, want the head and %q", word, g, want)
		}
	}
}

// A half note has a stem, as a quarter note has.
func TestHalfNoteHasAStem(t *testing.T) {
	r := note("noteheadHalf", 4, "", 0)
	if len(r.glyphs) != 1 || r.glyphs[0].r != 'h' {
		t.Errorf("glyphs %v, want the hollow head", r.glyphs)
	}
	if _, stems := split(r); len(stems) != 1 {
		t.Errorf("%d stems, want 1", len(stems))
	}
}

// A sign is drawn as large as its staff. A font's em is four staff
// spaces, 80 pixels here; raylib wants the height of the line, which in
// Leland is 4.024 em. GlyphWidth measures at the same size.
func TestGlyphSize(t *testing.T) {
	g := drawn(func(e *Engraver, b *renderer.CommandBuffer) {
		e.Glyph(b, "gClef", 0, bottom, black)
		if w := e.GlyphWidth("gClef"); !near(w, 20) {
			t.Errorf("a sign one space wide is %v, want 20", w)
		}
	}).glyphs
	if len(g) != 1 || !near(g[0].size, 80*4.024) {
		t.Errorf("drew %v, want one sign of size %v", g, 80*4.024)
	}
}

// A glyph the font does not have draws nothing: no crash, and no stem or
// ledger line without a head.
func TestUnknownGlyphDrawsNothing(t *testing.T) {
	const none = "noSuchGlyph"
	r := drawn(func(e *Engraver, b *renderer.CommandBuffer) {
		e.Glyph(b, none, 0, bottom, black)
		e.Ledgers(b, none, 0, bottom, -4, false, black)
		e.Ledgers(b, none, 0, bottom, -4, true, black)
		e.Head(b, none, 0, bottom, -4, "sharp", 0, black)
		if w := e.GlyphWidth(none); w != 0 {
			t.Errorf("an unknown glyph is %v wide, want 0", w)
		}
	})
	if len(r.lines) != 0 || len(r.glyphs) != 0 {
		t.Errorf("drew %v and %v, want nothing", r.lines, r.glyphs)
	}
}
