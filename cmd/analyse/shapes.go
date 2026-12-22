package main

// What the numbers in the logs stand for, in the words the page shows.
// The game writes numbers alone, so the lists here must have the order
// of its own: Kind, Style and Shapes in internal/drill/programs.go.

import "fmt"

// The kinds of question that are counted. The game has more of them, but
// an answer of any other kind is left out here.
const (
	kindInterval = iota
	kindChord
	kindScale
	kindDegree // of a key
)

var kindNames = []string{"Intervall", "Akkordar", "Skalaer", "Tonetrinn"}

// styleNames are how the tones were played: one after another up or
// down, or together.
var styleNames = [...]string{"oppover", "nedover", "samklang"}

// intervalNames are first the twelve intervals that are told apart by
// ear (drill.Heard), and then the augmented and diminished ones. Each of
// those sounds as one of the twelve, so they are asked for with the notes
// shown: what they tell of is reading, and not hearing.
var intervalNames = []string{
	"vesle sekund", "stor sekund", "vesle ters", "stor ters",
	"rein kvart", "tritonus", "rein kvint", "vesle sekst",
	"stor sekst", "vesle septim", "stor septim", "oktav",

	"forstørra sekund", "forminska ters", "forstørra ters",
	"forminska kvart", "forstørra kvart", "forminska kvint",
	"forstørra kvint", "forminska sekst", "forstørra sekst",
	"forminska septim", "forminska oktav",
}

// intervalShort are the same, as short as the grid needs: + is
// augmented and − diminished.
var intervalShort = []string{"v2", "s2", "v3", "s3", "r4", "tt",
	"r5", "v6", "s6", "v7", "s7", "r8",
	"2+", "3−", "3+", "4−", "4+", "5−", "5+", "6−", "6+", "7−", "8−"}

var chordNames = []string{"dur", "moll", "forminska", "forstørra",
	"sus4", "sus2", "dominantseptim", "maj7", "moll7",
	"halvforminska", "forminska septim"}

var scaleNames = []string{"dur", "naturleg moll", "harmonisk moll",
	"melodisk moll", "dorisk", "frygisk", "lydisk", "miksolydisk",
	"lokrisk", "durpentaton", "mollpentaton"}

// shapeName is the name of one shape of a kind. One that is not in the
// lists is shown by its number («nr. 12»).
func shapeName(kind, shape int) string {
	var names []string
	switch kind {
	case kindInterval:
		names = intervalNames
	case kindChord:
		names = chordNames
	case kindScale:
		names = scaleNames
	case kindDegree:
		return fmt.Sprintf("trinn %d", shape+1)
	}
	if shape >= 0 && shape < len(names) {
		return names[shape]
	}
	return fmt.Sprintf("nr. %d", shape)
}

// register is how high the root stood on the staff, in four parts. The
// borders are the C an octave below middle C, middle C itself, and the C
// an octave above it.
func register(root int) string {
	switch {
	case root < 21:
		return "djupt"
	case root < 28:
		return "lågt"
	case root < 35:
		return "midt"
	default:
		return "høgt"
	}
}
