package quiz

import (
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
)

// Round is what the questions are asked with just now: the lesson's
// choices, the way its tones go, and the clef. The game makes it anew each
// time it asks a kind for something, since the player may change the way
// between two questions, and Spel changes the clef.
type Round struct {
	// Choices are what may be answered: places in drill.Shapes[kind]
	Choices []int
	Enabled []bool // which of them have a button that can be pressed
	Style   drill.Style
	Bass    bool // written in the bass clef, and as much lower
	// Inverted: a chord is turned. Keys: a degree's key moves.
	Inverted, Keys bool
	Shown          bool // the notes are written before the answer
	Answered       bool // the question that stands is answered
}

// shape is the shape of a kind that a choice stands for.
func (r Round) shape(k drill.Kind, choice int) drill.Shape {
	return drill.Shapes[k][r.Choices[choice]]
}

// middleC is the C the clef has nearest the middle: middle C, and in the
// bass clef the C twelve letters under where it would be written.
func (r Round) middleC() int {
	if r.Bass {
		return gamut.MiddleC - gamut.BassShift
	}
	return gamut.MiddleC
}

// Tones are those of a shape on the question's root, turned as the
// question is.
func (s *shape) Tones(r Round, q *Question, choice int) []gamut.Tone {
	sh := r.shape(s.kind, choice)
	if r.Style == drill.StyleDown && q.Inversion == 0 && len(q.Tones) > 0 {
		// falling: from the same first tone, the top (Sak 178)
		return gamut.FromTop(sh, q.Tones[len(q.Tones)-1])
	}
	t, _ := gamut.Spell(sh, q.Root)
	if q.Inversion > 0 {
		t = gamut.Invert(t, q.Inversion)
		// on the same octave as the question's own
		if d := q.Tones[0].Midi - t[0].Midi; d >= 12 || d <= -12 {
			for i := range t {
				t[i].Midi += d / 12 * 12
				t[i].Diatonic += d / 12 * 7
			}
		}
	}
	return t
}

// Tones are the tonic and the degree, in the key of the question: the
// degree an octave down when it would lie above the h over middle c, which
// is the top key both upright and lying down, so every tone asked is on
// the keys however the phone is held. In the bass clef all this lies
// lower. (The piano shown is not asked: the layout asks for these tones to
// measure the staff, and would ask itself.)
func (*degree) Tones(r Round, q *Question, choice int) []gamut.Tone {
	t, _ := gamut.Spell(r.shape(drill.KindDegree, choice), q.Root)
	if t[1].Midi > gamut.NaturalMidi(r.middleC())+11 {
		t[1].Midi -= 12
		t[1].Diatonic -= 7
	}
	return t
}
