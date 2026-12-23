package quiz

import (
	"strings"

	"gehoer/internal/drill"
)

// Input is a key the player answers with: one of the keyboard's, or one of
// the piano's.
type Input struct {
	// Key is what the keyboard's key types, a small letter or a digit.
	// 0 for a key of the piano.
	Key rune
	// Small: the small interval of the number is meant (V before it).
	Small bool
	// Midi is the piano key's tone, when Key is 0.
	Midi int
}

// digits are the intervals the digits 2 to 8 name: the small and the
// large, or the perfect one for both.
var digits = [...]struct{ small, large int }{
	{drill.Min2, drill.Maj2},
	{drill.Min3, drill.Maj3},
	{drill.Perf4, drill.Perf4},
	{drill.Perf5, drill.Perf5},
	{drill.Min6, drill.Maj6},
	{drill.Min7, drill.Maj7},
	{drill.Octave, drill.Octave},
}

// letters are the keys of the notes, in the order of their letters. B is
// one more key for the last: b is h with a flat, and a key has each letter
// once, so the letter alone tells the degree.
const letters = "cdefgah"

// Answer reads an interval by its name: 6 is stor sekst, and small, vesle
// sekst; T is tritonus. A chord or a scale is answered by the number of
// its button.
func (s *shape) Answer(r Round, _ *Question, in Input) (choice int,
	known bool) {
	switch {
	case s.kind != drill.KindInterval:
		return r.button(in.Key)
	case in.Key == 't':
		return r.find(drill.Tritone), true
	case in.Key < '2' || in.Key > '8':
		return -1, false
	}
	d := digits[in.Key-'2']
	if in.Small {
		return r.find(d.small), true
	}
	return r.find(d.large), true
}

// Answer reads a degree by its number (1 the tonic, 5 the dominant), by
// the letter of its note, or by a key of the piano with the note's name.
func (d *degree) Answer(r Round, q *Question, in Input) (choice int,
	known bool) {
	if in.Key == 0 {
		for i := range r.Choices {
			if d.Tones(r, q, i)[1].Midi%12 == in.Midi%12 {
				return i, true
			}
		}
		return -1, false
	}
	if in.Key >= '1' && in.Key <= '7' {
		return r.find(int(in.Key - '1')), true
	}
	letter := strings.IndexRune(letters, in.Key)
	if in.Key == 'b' {
		letter = len(letters) - 1
	}
	if letter < 0 {
		return -1, false
	}
	for i := range r.Choices {
		if d.Tones(r, q, i)[1].Diatonic%7 == letter {
			return i, true
		}
	}
	return -1, true
}

// find is the choice that stands for a shape, or -1 if the lesson has it
// not.
func (r Round) find(shape int) int {
	for i, s := range r.Choices {
		if s == shape {
			return i
		}
	}
	return -1
}

// button is the choice of the button with a number: 1 the first, 0 the
// tenth. A number with no button left free means nothing.
func (r Round) button(key rune) (choice int, known bool) {
	if key < '0' || key > '9' {
		return -1, false
	}
	i := (int(key-'0') + 9) % 10
	if i >= len(r.Enabled) || !r.Enabled[i] {
		return -1, false
	}
	return i, true
}
