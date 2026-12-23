package game

// Two things that hang on the kind of question, and that neither the
// trace nor the question table tries: which answer a key of the keyboard
// gives, and which roots are drawn on a phone held upright.
//
// They need a window and the sound, so TestMain makes them.

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
)

// kindPinsMade is what TestMain found wrong.
var kindPinsMade []string

// makeKindPins runs the checks in one window.
func makeKindPins() []string {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return []string{fault}
	}
	c := &checker{tr: tr, g: tr.g}
	c.intervalKeys()
	c.degreeKeys()
	c.uprightRoots()
	return c.found
}

// Each kind takes its own keys, and draws its own roots.
func TestKindPins(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the checks need a window: " + windowSkip)
	}
	for _, w := range kindPinsMade {
		t.Error(w)
	}
}

// begin opens lesson n of a program with nothing saved.
func (c *checker) begin(name, program string, n int) {
	c.name, c.tr.name = name, name
	c.tr.fresh()
	c.g.startLesson(c.tr.program(program), n)
}

// typed is the answer a key gives to the question that stands, small when
// V was pressed before it: its number among the buttons, or - when there
// is none.
func (c *checker) typed(key rune, small bool) string {
	g := c.g
	g.answered, g.chosen, g.unlockAt = false, -1, 0
	choice, _ := g.asks.Answer(g.round(), &g.q,
		quiz.Input{Key: key, Small: small})
	g.answer(choice)
	if g.chosen < 0 {
		return "-"
	}
	return fmt.Sprint(g.chosen)
}

// intervalKeys tries the digits, each with V before it and without, and
// T: in the lesson of all twelve, and in the first, of a few.
func (c *checker) intervalKeys() {
	for _, l := range []struct {
		name   string
		lesson int
		want   string
	}{
		{"keys, all intervals", 12,
			"0/1 2/3 4/4 6/6 7/8 9/10 11/11 T5"},
		{"keys, augmented and diminished", 20,
			"-/- -/- -/- -/- -/- -/- -/- T-"},
	} {
		c.begin(l.name, "intervall", l.lesson)
		var got []string
		for _, d := range "2345678" {
			got = append(got, c.typed(d, true)+"/"+
				c.typed(d, false))
		}
		got = append(got, "T"+c.typed('t', false))
		if now := strings.Join(got, " "); now != l.want {
			c.wrongf("answers %s, want %s", now, l.want)
		}
	}
}

// degreeKeys tries the numbers 1 to 7 and the letters from c to h, in
// keys wanted.
func (c *checker) degreeKeys() {
	for _, l := range []struct {
		name, program    string
		lesson, tonic    int
		numbers, letters string
	}{
		{"keys, three degrees", "tonetrinn", 0, onC,
			"0 - 1 - 2 - -", "0 - 1 - 2 - -"},
		{"keys, degrees in D", "tonetrinn", 6, onD,
			"0 1 2 3 4 5 6", "6 0 1 2 3 4 5"},
		{"keys, the circle round F", "kvintsirkel", 8, onF,
			"0 1 2 3 4 5 -", "4 5 - 0 1 2 3"},
	} {
		c.begin(l.name, l.program, l.lesson)
		if !c.inKey(l.tonic, func() { c.g.ask(0) }) {
			c.wrongf("tonic %d never comes", l.tonic)
			continue
		}
		var numbers, letters []string
		for i := range 7 {
			numbers = append(numbers,
				c.typed(rune("1234567"[i]), false))
			letters = append(letters,
				c.typed(rune("cdefgah"[i]), false))
		}
		if now := strings.Join(numbers, " "); now != l.numbers {
			c.wrongf("numbers %s, want %s", now, l.numbers)
		}
		if now := strings.Join(letters, " "); now != l.letters {
			c.wrongf("letters %s, want %s", now, l.letters)
		}
	}
}

// uprightRoots draws the roots on a phone held upright: the seven white
// keys of the octave shown, whatever the kind. Lying down a chord has six
// and a scale five.
func (c *checker) uprightRoots() {
	if !look.Touch {
		return // the Mac's window is never upright
	}
	w, h := look.ScreenWidth, look.ScreenHeight
	defer func() { look.ScreenWidth, look.ScreenHeight = w, h }()
	look.ScreenWidth, look.ScreenHeight = 800, 1600
	const c4 = gamut.MiddleC
	for _, l := range []struct {
		name, program string
		lesson        int
		first, last   int
	}{
		{"upright, intervals", "intervall", 12, c4, c4 + 6},
		// the octave shown in the F clef is that under middle C
		{"upright, F clef", "bass", 5, c4 - 7, c4 - 1},
		{"upright, chords", "akkordar", 0, c4, c4 + 6},
		{"upright, inverted", "akkordar", 14, c4, c4 + 6},
		{"upright, scales", "skalaer", 3, c4, c4 + 6},
		// a key is drawn in its own way: C to A
		{"upright, degrees", "tonetrinn", 6, c4, c4 + 5},
	} {
		c.begin(l.name, l.program, l.lesson)
		c.rootsAre(l.first, l.last)
	}

	// Spel's later levels have the whole staff, upright too
	c.name, c.tr.name = "upright, Spel", "upright, Spel"
	c.tr.fresh()
	spel(5)(c.tr)
	for i, s := range c.g.lesson.Choices {
		if s != drill.Octave {
			continue
		}
		c.g.blitz.Bass = false
		c.rootsOf(i, c4-2, c4+7) // A3 to C5
	}
}

// rootsAre compares the roots the lesson's first choice is asked on with
// those wanted, every one from first to last.
func (c *checker) rootsAre(first, last int) { c.rootsOf(0, first, last) }

// rootsOf does so for a choice.
func (c *checker) rootsOf(choice, first, last int) {
	var got, want []int
	for range 400 {
		c.g.ask(choice)
		if !slices.Contains(got, c.g.q.Root) {
			got = append(got, c.g.q.Root)
		}
	}
	slices.Sort(got)
	for r := first; r <= last; r++ {
		want = append(want, r)
	}
	if !slices.Equal(got, want) {
		c.wrongf("roots %v, want %v", got, want)
	}
}
