package quiz

import "gehoer/internal/gamut"

// Question is one question as it is asked: which answer is right, and the
// tones it is asked with.
type Question struct {
	Choice int // the right answer, by its place in the lesson's choices
	// Tones are its tones, lowest first: the root first, unless inverted
	Tones []gamut.Tone
	Root  int // the root, counted in letters (gamut)
	// Inversion is a chord's: how many of its lowest tones went up an
	// octave
	Inversion int
}
