package gamut

import (
	"testing"

	"gehoer/internal/drill"
)

// A fifth up from C, twelve times, goes once round the circle.
func TestPlace(t *testing.T) {
	tonic := NaturalMidi(letter("C1"))
	for i := range 13 {
		if got := Place(tonic); got != i%12 {
			t.Errorf("%d fifths over C: place %d", i, got)
		}
		tonic += 7
	}
	for note, want := range map[string]int{
		"C4": 0, "G4": 1, "D4": 2, "A4": 3, "E4": 4, "B4": 5, "F4": 11,
	} {
		if got := Place(NaturalMidi(letter(note))); got != want {
			t.Errorf("%s at %d, want %d", note, got, want)
		}
	}
}

// The neighbours of a key, by the degree their tonic is on. The minor
// ones stand where their relative major does, a minor third over.
func TestNeighbour(t *testing.T) {
	minors := []bool{false, true, true, false, false, true}
	for _, home := range []string{"C4", "D4", "F4", "B3"} {
		key, _ := Spell(shape(t, drill.KindScale, "dur"), letter(home))
		for d, wantMinor := range minors {
			major := key[d].Midi
			if wantMinor {
				major += 3
			}
			want := Place(major)
			got, minor := Neighbour(Place(key[0].Midi), d)
			if got != want || minor != wantMinor {
				t.Errorf("%d in %s: place %d, minor %v; "+
					"want %d, %v", d+1, home, got, minor,
					want, wantMinor)
			}
		}
	}
}

// The signature of a key has the signs its scale needs, as many and on
// the same notes: D major has F sharp and C sharp.
func TestSignature(t *testing.T) {
	scale := shape(t, drill.KindScale, "dur")
	for root := letter("C4"); root <= letter("B4"); root++ {
		key, _ := Spell(scale, root)
		name := written(key[0]) + " major"
		inScale := map[byte]string{} // the letters with a sign
		for _, tone := range key {
			if tone.Accidental != "" {
				inScale[written(tone)[0]] = tone.Accidental
			}
		}
		sign, at := KeySignature(Signs(Place(key[0].Midi)))
		if len(at) != len(inScale) {
			t.Errorf("%s: %d signs, its scale has %d", name,
				len(at), len(inScale))
		}
		for _, pos := range at {
			note := written(Tone{Diatonic: letter("E4") + pos})
			if inScale[note[0]] != sign {
				t.Errorf("%s: a %s at %s, not in its scale",
					name, sign, note)
			}
		}
	}
}

// A caller may add to the signs it is given without writing over the
// tables every signature is cut from.
func TestSignatureLeavesTables(t *testing.T) {
	sharps, flats := SharpPos, FlatPos
	for signs := -6; signs <= 6; signs++ {
		_, at := KeySignature(signs)
		_ = append(at, 99)
	}
	if SharpPos != sharps || FlatPos != flats {
		t.Errorf("the tables were written over: %v, %v",
			SharpPos, FlatPos)
	}
}

// The signs come in the order every pupil learns, the flats as the
// sharps read backwards; C has none, and F sharp, at the foot, six.
func TestSignOrder(t *testing.T) {
	order := func(places [7]int) (letters string) {
		for _, pos := range places {
			note := written(Tone{Diatonic: letter("E4") + pos})
			letters += note[:1]
		}
		return letters
	}
	if got := order(SharpPos); got != "FCGDAEB" {
		t.Errorf("the sharps: %s", got)
	}
	if got := order(FlatPos); got != "BEADGCF" {
		t.Errorf("the flats: %s", got)
	}
	for place, want := range []int{0, 1, 2, 3, 4, 5, 6,
		-5, -4, -3, -2, -1} {
		if got := Signs(place); got != want {
			t.Errorf("place %d: %d signs, want %d", place, got,
				want)
		}
	}
}
