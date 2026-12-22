package gamut

import (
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
