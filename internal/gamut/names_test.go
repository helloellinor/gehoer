package gamut

import (
	"strings"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
)

// The Norwegian names of a letter and its sign, as the game says them.
func TestNoteNames(t *testing.T) {
	cases := []struct {
		diatonic   int
		accidental string
		want       string
	}{
		{28, "", "c"}, {34, "", "h"}, {34, "flat", "b"},
		{30, "flat", "ess"}, {33, "flat", "ass"},
		{31, "sharp", "fiss"}, {29, "flat", "dess"},
		{30, "sharp", "eiss"}, {35, "sharp", "ciss"},
	}
	nn := localization.Nynorsk
	for _, c := range cases {
		got := nn.NoteNames(c.diatonic, c.accidental)[0]
		if got != c.want {
			t.Errorf("NoteNames(%d, %q) = %q, want %q",
				c.diatonic, c.accidental, got, c.want)
		}
	}
}

// Every letter with a double sign has a name of its own, never that of the
// letter alone. NAOB has the Norwegian flats, letter by letter.
func TestDoubleSigns(t *testing.T) {
	for _, l := range []struct {
		in   *localization.Language
		sign string
		want string // from c up to h
	}{
		{localization.Nynorsk, "doubleflat", "cessess dessess " +
			"essess fessess gessess assess hessess"},
		{localization.Nynorsk, "doublesharp", "cississ dississ " +
			"eississ fississ gississ aississ hississ"},
		{localization.Bokmal, "doubleflat", "cessess dessess " +
			"essess fessess gessess assess hessess"},
		{localization.English, "doubleflat",
			"cbb dbb ebb fbb gbb abb bbb"},
		{localization.English, "doublesharp",
			"c## d## e## f## g## a## b##"},
	} {
		var got []string
		for i := range 7 {
			got = append(got, l.in.NoteNames(i, l.sign)[0])
		}
		if now := strings.Join(got, " "); now != l.want {
			t.Errorf("%s, %s:\n got %s\nwant %s", l.in.Name,
				l.sign, now, l.want)
		}
	}
}

// A fourth above F is B flat: the tone a beginner most easily misnames.
func TestFourthAboveF(t *testing.T) {
	fourth := drill.Shape{Steps: []int{3}, Semis: []int{5}}
	tones, simple := Spell(fourth, 31)
	b := tones[1]
	names := localization.Nynorsk.NoteNames(b.Diatonic, b.Accidental)
	if !simple || names[0] != "b" {
		t.Fatalf("fourth above f = %v", names)
	}
}
