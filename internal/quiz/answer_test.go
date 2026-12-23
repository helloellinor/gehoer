package quiz

import (
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
)

// A key that means nothing to the kind is not known, and the game leaves
// it for Basso. One that means something the lesson has not is known, and
// answers nothing.
func TestAnswerKnowsItsKeys(t *testing.T) {
	drill.BuildShapes()
	interval := Asked{Kind: drill.KindInterval}
	chord := Asked{Kind: drill.KindChord}
	degree := Asked{Kind: drill.KindDegree}
	// two choices, the second with its button off
	r := Round{Choices: []int{0, 4}, Enabled: []bool{true, false}}
	q := &Question{Root: gamut.MiddleC}
	const nothing = -1
	var s Set
	for _, c := range []struct {
		name   string
		asked  Asked
		in     Input
		choice int
		known  bool
	}{
		{"interval, 9", interval, Input{Key: '9'}, nothing, false},
		{"interval, 1", interval, Input{Key: '1'}, nothing, false},
		{"interval, c", interval, Input{Key: 'c'}, nothing, false},
		{"interval, 8", interval, Input{Key: '8'}, nothing, true},
		{"interval, V2", interval, Input{Key: '2', Small: true}, 0,
			true},
		{"chord, 1", chord, Input{Key: '1'}, 0, true},
		{"chord, a button off", chord, Input{Key: '2'}, nothing,
			false},
		{"chord, 0", chord, Input{Key: '0'}, nothing, false},
		{"chord, t", chord, Input{Key: 't'}, nothing, false},
		{"degree, 5", degree, Input{Key: '5'}, 1, true},
		{"degree, 2", degree, Input{Key: '2'}, nothing, true},
		{"degree, 8", degree, Input{Key: '8'}, nothing, false},
		{"degree, g", degree, Input{Key: 'g'}, 1, true},
		{"degree, b", degree, Input{Key: 'b'}, nothing, true},
		{"degree, t", degree, Input{Key: 't'}, nothing, false},
		{"degree, piano g", degree, Input{Midi: 55}, 1, true},
		{"degree, piano f", degree, Input{Midi: 53}, nothing, false},
	} {
		choice, known := s.For(c.asked).Answer(r, q, c.in)
		if choice != c.choice || known != c.known {
			t.Errorf("%s: %d, %t; want %d, %t", c.name,
				choice, known, c.choice, c.known)
		}
	}
}
