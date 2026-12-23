package quiz

import (
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
)

// Hidden is the tone of the bonus round. Of an interval it is the one not
// written before the answer, unless the notes were shown from the start.
// Of an inverted chord it is the root, which is not the lowest, written
// tone. A chord in root position and a scale have no bonus round.
func (s *shape) Hidden(r Round, q *Question) (t gamut.Tone, asked bool) {
	if s.kind == drill.KindInterval {
		if r.Style == drill.StyleDown {
			return q.Tones[0], !r.Shown
		}
		return q.Tones[1], !r.Shown
	}
	if q.Inversion > 0 {
		for _, t := range q.Tones {
			if t.Diatonic%7 == q.Root%7 {
				return t, true
			}
		}
	}
	return q.Tones[0], false
}

// Hidden is the degree, but its name was the answer: there is no bonus.
func (*degree) Hidden(_ Round, q *Question) (t gamut.Tone, asked bool) {
	return q.Tones[1], false
}
