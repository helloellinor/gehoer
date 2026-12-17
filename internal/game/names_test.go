package game

import "testing"

func TestNoteNames(t *testing.T) {
	cases := []struct {
		diatonic   int
		accidental string
		want       string
	}{
		{28, "", "c"}, {34, "", "h"}, {34, "flat", "b"}, {30, "flat", "ess"}, {33, "flat", "ass"},
		{31, "sharp", "fiss"}, {29, "flat", "dess"}, {30, "sharp", "eiss"}, {35, "sharp", "ciss"},
	}
	for _, c := range cases {
		if got := nynorsk.noteNames(tone{diatonic: c.diatonic, accidental: c.accidental})[0]; got != c.want {
			t.Errorf("nynorsk.noteNames(%d, %q) = %q, want %q", c.diatonic, c.accidental, got, c.want)
		}
	}
}

// A fourth above F is B flat: the tone a beginner most easily misnames.
func TestFourthAboveF(t *testing.T) {
	tones, simple := tonesOf(shape{steps: []int{3}, semis: []int{5}}, 31)
	if !simple || nynorsk.noteNames(tones[1])[0] != "b" {
		t.Fatalf("fourth above f = %v", nynorsk.noteNames(tones[1]))
	}
}
