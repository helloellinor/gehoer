// Package gamut spells tones: it works out which note on the staff a tone
// is written as, and which key on the piano that note is.
//
// The word is gamma + ut. Gamma, the Greek G, was the lowest note Guido
// of Arezzo taught from, and ut the syllable it was sung on. It was first
// the name of that one note, then of the whole row of notes above it, and
// at last of the whole range of anything. The note is still here: the G
// on the bottom line of the bass staff, number 18 below.
//
// # Two ways to count
//
// A tone is counted in two ways, and most of this package goes from the
// one to the other.
//
// The ear and the piano count half steps. That number is the tone's midi
// number: middle C is 60, the black key just over it 61, D is 62.
//
// The eye and the staff count letters. That number is called diatonic
// here: middle C is 28, D is 29, E is 30. Seven letters make an octave, so
// the next C is 35. Sharps and flats do not change the number, for they
// do not move the note: F and F sharp are both 31.
//
// # Spelling
//
// F sharp and G flat are the same key on the piano, 66. But F sharp is
// written where F stands (31) with a sharp before it, and G flat where G
// stands (32) with a flat before it. So the key alone does not say how to
// write it. What does, is where the tone comes from:
//
//	a major third over D        2 letters up, 4 half steps: F sharp
//	a diminished fourth over D  3 letters up, 4 half steps: G flat
//
// That is why a [drill.Shape] holds both numbers for each of its tones,
// the letters (Steps) and the half steps (Semis). [Spell] goes up the
// letters and looks at the white key it finds there. If the tone lies a
// half step over that key, the note needs a sharp; if it lies a half step
// under, a flat.
//
// # Places on the staff
//
// A staff position counts lines and spaces from the bottom line, which is
// 0: the space over it is 1, the next line 2, the top line 8. Below the
// staff the numbers go under nought. In the treble clef the bottom line
// is E, so middle C stands on -2, one ledger line down. See [StaffPos].
//
// In the bass clef the same lines mean other notes: the bottom line is G,
// twelve letters under the treble's E. That is the bass shift. Add
// [BassShift] to the note, and it may be placed as if in the treble clef:
// that low G is 18, 18 + 12 is 30, and 30 is the E on the bottom line.
//
// # What it leaves to others
//
// Nothing is drawn or played here. The caller chooses the clef and the
// root, and localization.NoteNames makes a note's name (fiss, f#) of its
// letter and its sign, [Tone]'s Diatonic and Accidental.
package gamut

import "gehoer/internal/drill"

// MiddleC is the C between the two staves, counted in letters. The count
// begins four octaves under it, so no note on the staff is below nought.
const MiddleC = drill.MiddleC

// BassShift is how many letters lower the bass clef lies: its bottom line
// is G2, twelve under the treble clef's E4.
const BassShift = 12

// Tone is a tone as it is both written and heard.
type Tone struct {
	Diatonic int // the letter, counted: 28 is middle C, 29 the D over it
	Midi     int // the key on the piano, counted: 60 is middle C
	// Accidental is the sign before the note: "sharp", "flat",
	// "doublesharp", "doubleflat", or "" for none.
	Accidental string
}

// NaturalMidi gives the piano key of a letter with no sign before it, a
// white key: 28, middle C, is 60, and 30, the E over it, is 64. The white
// keys from C are the major scale on C, so the scale's half steps say
// where they lie. diatonic must not be under nought.
func NaturalMidi(diatonic int) int {
	return 12*(diatonic/7+1) + drill.MajorSemis[diatonic%7]
}

// HalfAbove reports whether the next white key is only a half step up,
// with no black key between: so it is from E to F and from B (the
// Norwegian h) to C.
func HalfAbove(diatonic int) bool {
	return diatonic%7 == 2 || diatonic%7 == 6 // C is 0
}

// StaffPos gives the place on the staff in the treble clef: 0 is the
// bottom line, E4, and each line or space up is one more. For the bass
// clef, add BassShift to the note first.
func StaffPos(diatonic int) int {
	return diatonic - 30 // E4, the bottom line
}
