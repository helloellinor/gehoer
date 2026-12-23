package gamut

// The circle of fifths. The twelve major keys stand round it as the hours
// on a clock, a fifth up for each step with the clock: C at 0, the top, G
// at 1, D at 2, and round by F at 11 to C again. Each step on is a sharp
// more, or a flat less. Inside each major key stands its relative minor,
// which has the same signs: A minor inside C.

// Place is where a major key stands on the circle, by the midi number of
// its tonic, in any octave: 0 for C, 1 for G, 11 for F.
//
// A step on the circle is seven half steps on the piano, and seven times
// seven is one more than four octaves (49 and 48). So the same sum goes
// both ways: seven times the place gives the tonic, and seven times the
// tonic gives the place, when whole octaves are taken away.
func Place(tonic int) int {
	return tonic % 12 * 7 % 12
}

// MinorDegree reports whether the key on a degree of a major key is
// minor: so it is on 2, 3 and 6, while 1, 4 and 5 are major. Degrees are
// counted from nought here: 0 is the tonic, 5 the sixth.
func MinorDegree(d int) bool { return d == 1 || d == 2 || d == 5 }

// Neighbour is where the key on degree d of the home key stands: its
// place, and whether in the inner ring, among the minor keys. The keys on
// 4 and 2 lie one place back from home, those on 5 and 3 one place on,
// and the one on 6 inside home itself. Round C these are F and D minor,
// G and E minor, and A minor.
func Neighbour(home, d int) (place int, minor bool) {
	step := 0
	switch d {
	case 3, 1:
		step = -1
	case 4, 2:
		step = 1
	}
	return (home + step + 12) % 12, MinorDegree(d)
}

// Signs is how many signs the keys at a place have: sharps as a number
// over nought, flats as one under it. C has none, G one sharp (1), F one
// flat (-1). At the foot, 6, both F sharp (six sharps) and G flat (six
// flats) could stand; it counts as sharps.
func Signs(place int) int {
	if place > 6 {
		return place - 12
	}
	return place
}

// Where the signs of a key signature stand in the treble clef, as staff
// positions, in the order they come. The sharps come a fifth up each time
// (F C G D A E B), and the flats the same way back (B E A D G C F). Each
// is written in the octave that keeps it on the staff. In the bass clef
// they all stand one line lower, 2 less.
var (
	SharpPos = [...]int{8, 5, 9, 6, 3, 7, 4}
	FlatPos  = [...]int{4, 7, 3, 6, 2, 5, 1}
)

// KeySignature is how a signature of n signs, as Signs counts them, is
// written: which sign, "sharp" or "flat", and where each one stands. The
// places are lent: look, and change nothing in them.
//
// The third number in [:n:n] is the slice's capacity. With no room to
// spare, an append makes a copy and leaves the places here alone.
func KeySignature(n int) (sign string, at []int) {
	if n < 0 {
		return "flat", FlatPos[:-n:-n]
	}
	return "sharp", SharpPos[:n:n]
}
