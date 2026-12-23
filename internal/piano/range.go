package piano

// A Range is the tones the piano has keys for, from its lowest c to its
// highest h, both with a key. A tone is a midi number: 60 is middle c,
// and each half step is one more.
type Range struct{ Lo, Hi int }

// The lowest tones a piano may begin on: middle c, and the c one octave
// and two octaves under it.
const (
	middleC   = 60
	oneUnder  = middleC - 12
	twoUnder  = middleC - 24
	perOctave = 12
)

// RangeOf is the tones on a piano of n octaves (Octaves). They begin on
// middle c, so the keys lie where the notes on the staff are and only one
// key is the right one. In the bass clef they begin lower: one octave
// lower on a piano of one octave, two on one of two.
//
// under asks for an octave under middle c in the treble clef too, for the
// bass of a cadence. Only a piano of two octaves has room for it.
func RangeOf(n int, bass, under bool) Range {
	lo := middleC
	switch {
	case bass && n == 2:
		lo = twoUnder
	case bass, under && n == 2:
		lo = oneUnder
	}
	return Range{lo, lo + n*perOctave - 1}
}

// Onto is the tone midi moved by octaves until it is on the keys. The
// name is the same, and that is what a key can show of a tone it has no
// room for.
func (r Range) Onto(midi int) int {
	for midi < r.Lo {
		midi += perOctave
	}
	for midi > r.Hi {
		midi -= perOctave
	}
	return midi
}

// Key is the key the tone midi is played on: how many half steps it is
// above the lowest key, once it is on the keys (Onto).
func (r Range) Key(midi int) int { return r.Onto(midi) - r.Lo }

// Shade is where the tone midi lies: above the keys, below or on them.
func (r Range) Shade(midi int) Shade {
	switch {
	case midi > r.Hi:
		return Above
	case midi < r.Lo:
		return Below
	}
	return On
}
