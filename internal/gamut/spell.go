package gamut

import "gehoer/internal/drill"

// accidentalNames are the signs by how many half steps they move a white
// key: a sharp one up, a flat one down.
var accidentalNames = map[int]string{-2: "doubleflat", -1: "flat",
	1: "sharp", 2: "doublesharp"}

// Spell writes a shape (an interval, a chord or a scale) upwards from a
// root, which is a white key. A fourth on F (31) gives F and B flat.
//
// simple is false if a tone needs more than one sharp or flat. The
// diminished seventh chord on F does: F, A flat, C flat, E double flat.
// That is hard to read, and the caller may choose another root.
func Spell(sh drill.Shape, root int) (tones []Tone, simple bool) {
	rootMidi := NaturalMidi(root)
	tones = make([]Tone, 1, 1+len(sh.Steps))
	tones[0] = Tone{Diatonic: root, Midi: rootMidi}
	simple = true
	for i := range sh.Steps {
		d := root + sh.Steps[i]
		m := rootMidi + sh.Semis[i]
		diff := m - NaturalMidi(d)
		if diff < -1 || diff > 1 {
			simple = false
		}
		tones = append(tones, Tone{Diatonic: d, Midi: m,
			Accidental: accidentalNames[diff]})
	}
	return
}

// FromTop writes a shape down from its top tone, lowest first, as Spell
// does up from its root. A fourth down from B flat gives F and B flat.
// Here the lowest tone may have a sign of its own.
func FromTop(sh drill.Shape, top Tone) []Tone {
	n := len(sh.Steps)
	if n == 0 {
		return []Tone{top}
	}
	ds, ms := sh.Steps[n-1], sh.Semis[n-1]
	rootD, rootM := top.Diatonic-ds, top.Midi-ms
	tones := make([]Tone, 1, 1+n)
	tones[0] = Tone{Diatonic: rootD, Midi: rootM,
		Accidental: accidentalNames[rootM-NaturalMidi(rootD)]}
	for i := range sh.Steps {
		d, m := rootD+sh.Steps[i], rootM+sh.Semis[i]
		tones = append(tones, Tone{Diatonic: d, Midi: m,
			Accidental: accidentalNames[m-NaturalMidi(d)]})
	}
	tones[n] = top // the very tone heard
	return tones
}

// highest is the C two octaves over middle C, the top of an inversion.
const highest = 84

// Invert raises the lowest k tones of a chord an octave: its k-th
// inversion, still lowest first. C E G becomes E G C, and then G C E.
// Should it then reach too high, the whole comes down an octave.
func Invert(tones []Tone, k int) []Tone {
	out := append([]Tone{}, tones[k:]...)
	for _, t := range tones[:k] {
		t.Diatonic += 7
		t.Midi += 12
		out = append(out, t)
	}
	if out[len(out)-1].Midi > highest {
		for i := range out {
			out[i].Diatonic -= 7
			out[i].Midi -= 12
		}
	}
	return out
}

// WayHome is the way from a tone of a major key to the key's tonic, the
// tone itself first: 2, 3 and 4 step down to 1, and 5, 6 and 7 step up to
// the 1 above. In C, F goes home by E and D to C, and A by B to C.
//
// d may stand in any octave, and the way ends on the tonic next to it
// there, whichever octave the tonic given is in. The tonic is at home
// already: its way is itself alone.
func WayHome(tonic, d Tone) []Tone {
	// the degree, 0 for the tonic
	k := ((d.Diatonic-tonic.Diatonic)%7 + 7) % 7
	base := d.Midi - drill.MajorSemis[k] // the tonic in the tone's octave
	step := -1
	if k >= 4 {
		step = 1
	}
	var out []Tone
	for j := k; ; j += step {
		dia := d.Diatonic - k + j
		m := base + drill.MajorSemis[j]
		out = append(out, Tone{Diatonic: dia, Midi: m,
			Accidental: accidentalNames[m-NaturalMidi(dia)]})
		if j == 0 || j == 7 {
			break
		}
	}
	return out
}

// SpellNear writes the key midi as near the letter as it can, with one
// sharp or flat at most: a wrong tone beside the right one. On the letter
// itself first, then one up or down, then two. Both are on the piano.
func SpellNear(midi, letter int) Tone {
	for away := 0; ; away++ {
		for _, d := range [...]int{letter + away, letter - away} {
			diff := midi - NaturalMidi(max(0, d))
			if diff >= -1 && diff <= 1 {
				return Tone{Diatonic: d, Midi: midi,
					Accidental: accidentalNames[diff]}
			}
		}
	}
}
