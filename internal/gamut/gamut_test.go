package gamut

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"gehoer/internal/drill"
)

// The notes below are written as musicians write them, with the octave's
// number after: C4 is middle C, Bb3 the B flat under it, and the numbers
// change at C.

func TestMain(m *testing.M) {
	drill.BuildShapes()
	os.Exit(m.Run())
}

// written gives tones as text: "D4 F#4 A4".
func written(tones ...Tone) string {
	signs := map[string]string{"sharp": "#", "flat": "b",
		"doublesharp": "##", "doubleflat": "bb"}
	var out []string
	for _, t := range tones {
		out = append(out, fmt.Sprintf("%c%s%d",
			"CDEFGAB"[t.Diatonic%7], signs[t.Accidental],
			t.Diatonic/7))
	}
	return strings.Join(out, " ")
}

// letter is a note without a sign, from its text: "E4" is 30.
func letter(note string) int {
	return strings.IndexByte("CDEFGAB", note[0]) + 7*int(note[1]-'0')
}

// shape finds a shape by its name in the game.
func shape(t *testing.T, kind drill.Kind, name string) drill.Shape {
	t.Helper()
	for _, sh := range drill.Shapes[kind] {
		if sh.Name == name {
			return sh
		}
	}
	t.Fatalf("no shape is named %q", name)
	return drill.Shape{}
}

// The white keys, from the lowest A on a piano to its highest C.
func TestNaturalMidi(t *testing.T) {
	for note, want := range map[string]int{
		"A0": 21, "G2": 43, "C4": 60, "D4": 62, "E4": 64, "F4": 65,
		"G4": 67, "A4": 69, "B4": 71, "C5": 72, "C8": 108,
	} {
		if got := NaturalMidi(letter(note)); got != want {
			t.Errorf("%s is key %d, want %d", note, got, want)
		}
	}
	if letter("C4") != MiddleC {
		t.Errorf("middle C is %d, want %d", letter("C4"), MiddleC)
	}
}

// Two pairs of white keys in each octave have no black key between.
func TestHalfAbove(t *testing.T) {
	for d := letter("C1"); d <= letter("C7"); d++ {
		name := written(Tone{Diatonic: d})
		want := name[0] == 'E' || name[0] == 'B'
		if got := HalfAbove(d); got != want {
			t.Errorf("a half step over %s: %v", name, got)
		}
		steps := NaturalMidi(d+1) - NaturalMidi(d)
		if want != (steps == 1) {
			t.Errorf("%s: %d half steps to the next", name, steps)
		}
	}
}

// The five lines from the bottom, E G B D F in the treble clef and
// G B D F A in the bass clef. Middle C is one ledger line under the one
// staff and one over the other.
func TestStaffPos(t *testing.T) {
	for i, note := range []string{"E4", "G4", "B4", "D5", "F5"} {
		if got := StaffPos(letter(note)); got != 2*i {
			t.Errorf("treble: %s at %d, want %d", note, got, 2*i)
		}
	}
	for i, note := range []string{"G2", "B2", "D3", "F3", "A3"} {
		if got := StaffPos(letter(note) + BassShift); got != 2*i {
			t.Errorf("bass: %s at %d, want %d", note, got, 2*i)
		}
	}
	under, over := StaffPos(MiddleC), StaffPos(MiddleC+BassShift)
	if under != -2 || over != 10 {
		t.Errorf("middle C at %d and %d, want -2 and 10", under, over)
	}
}

// F sharp and G flat are one key on the piano, and stand on two places.
func TestOneKeyTwoSpellings(t *testing.T) {
	major := shape(t, drill.KindInterval, "stor ters")
	diminished := shape(t, drill.KindInterval, "forminska kvart")
	up, _ := Spell(major, letter("D4"))
	sharp := up[1]
	up, _ = Spell(diminished, letter("D4"))
	flat := up[1]
	if written(sharp) != "F#4" || written(flat) != "Gb4" {
		t.Errorf("over D4: %s and %s", written(sharp), written(flat))
	}
	if sharp.Midi != 66 || flat.Midi != 66 {
		t.Errorf("keys %d and %d, want 66", sharp.Midi, flat.Midi)
	}
	if StaffPos(sharp.Diatonic) != 1 || StaffPos(flat.Diatonic) != 2 {
		t.Error("F stands in the first space, G on the second line")
	}
}

func TestSpell(t *testing.T) {
	chord, scale := drill.KindChord, drill.KindScale
	for _, c := range []struct {
		kind drill.Kind
		name string
		root string
		want string
	}{
		{chord, "dur", "C4", "C4 E4 G4"},
		{chord, "dur", "D4", "D4 F#4 A4"},
		{chord, "moll", "C4", "C4 Eb4 G4"},
		{chord, "moll", "B3", "B3 D4 F#4"},
		{chord, "forstørra", "G4", "G4 B4 D#5"},
		{chord, "dominantseptim", "F4", "F4 A4 C5 Eb5"},
		{scale, "dur", "G4", "G4 A4 B4 C5 D5 E5 F#5 G5"},
		{scale, "dur", "F4", "F4 G4 A4 Bb4 C5 D5 E5 F5"},
		{scale, "harmonisk moll", "A3", "A3 B3 C4 D4 E4 F4 G#4 A4"},
		{scale, "dorisk", "D4", "D4 E4 F4 G4 A4 B4 C5 D5"},
		{scale, "frygisk", "E4", "E4 F4 G4 A4 B4 C5 D5 E5"},
		{scale, "durpentaton", "C4", "C4 D4 E4 G4 A4 C5"},
	} {
		tones, simple := Spell(shape(t, c.kind, c.name), letter(c.root))
		if got := written(tones...); got != c.want || !simple {
			t.Errorf("%s on %s: %s (simple %v), want %s", c.name,
				c.root, got, simple, c.want)
		}
	}
}

// Some shapes need two flats or two sharps before one note on some roots.
func TestSpellNotSimple(t *testing.T) {
	for _, c := range []struct{ name, root, want string }{
		{"forminska septim", "F4", "F4 Ab4 Cb5 Ebb5"},
		{"forstørra", "B3", "B3 D#4 F##4"},
	} {
		sh := shape(t, drill.KindChord, c.name)
		tones, simple := Spell(sh, letter(c.root))
		if got := written(tones...); got != c.want || simple {
			t.Errorf("%s on %s: %s (simple %v), want %s and not "+
				"simple", c.name, c.root, got, simple, c.want)
		}
	}
}

// Down from a tone the same shape is found as up from its root: here with
// every shape, on every white key of three octaves.
func TestFromTop(t *testing.T) {
	fourth := shape(t, drill.KindInterval, "rein kvart")
	b := Tone{Diatonic: letter("B4"), Midi: 70, Accidental: "flat"}
	if got := written(FromTop(fourth, b)...); got != "F4 Bb4" {
		t.Errorf("a fourth down from Bb4: %s", got)
	}
	third := shape(t, drill.KindInterval, "stor ters")
	c := Tone{Diatonic: MiddleC, Midi: 60}
	if got := written(FromTop(third, c)...); got != "Ab3 C4" {
		t.Errorf("a major third down from C4: %s", got)
	}
	for _, sh := range slices.Concat(drill.Shapes[:]...) {
		for root := letter("C3"); root < letter("C6"); root++ {
			up, _ := Spell(sh, root)
			down := FromTop(sh, up[len(up)-1])
			if !slices.Equal(up, down) {
				t.Errorf("%s: up %s, down %s", sh.Name,
					written(up...), written(down...))
			}
		}
	}
	if got := FromTop(drill.Shape{}, c); !slices.Equal(got, []Tone{c}) {
		t.Errorf("a shape of one tone: %s", written(got...))
	}
}

func TestInvert(t *testing.T) {
	major := shape(t, drill.KindChord, "dur")
	for _, c := range []struct {
		root string
		k    int
		want string
	}{
		{"C4", 0, "C4 E4 G4"},
		{"C4", 1, "E4 G4 C5"},
		{"C4", 2, "G4 C5 E5"},
		{"D4", 1, "F#4 A4 D5"},
		{"C5", 1, "E5 G5 C6"}, // C6 is the highest allowed
		{"D5", 1, "F#4 A4 D5"},
	} {
		tones, _ := Spell(major, letter(c.root))
		before := written(tones...)
		if got := written(Invert(tones, c.k)...); got != c.want {
			t.Errorf("%s, inversion %d: %s, want %s", before, c.k,
				got, c.want)
		}
		if after := written(tones...); after != before {
			t.Errorf("the chord itself became %s", after)
		}
	}
}

// Every tone of a key goes the short way home.
func TestWayHome(t *testing.T) {
	scale := shape(t, drill.KindScale, "dur")
	for root, ways := range map[string][]string{
		"C4": {"C4", "D4 C4", "E4 D4 C4", "F4 E4 D4 C4",
			"G4 A4 B4 C5", "A4 B4 C5", "B4 C5"},
		"D4": {"D4", "E4 D4", "F#4 E4 D4", "G4 F#4 E4 D4",
			"A4 B4 C#5 D5", "B4 C#5 D5", "C#5 D5"},
	} {
		key, _ := Spell(scale, letter(root))
		for i, want := range ways {
			got := written(WayHome(key[0], key[i])...)
			if got != want {
				t.Errorf("%d in %s: %s, want %s", i+1, root,
					got, want)
			}
		}
	}
	// a tone under the tonic goes home where it is
	c := Tone{Diatonic: MiddleC, Midi: 60}
	b := Tone{Diatonic: letter("B3"), Midi: 59}
	if got := written(WayHome(c, b)...); got != "B3 C4" {
		t.Errorf("home from B3: %s", got)
	}
}
