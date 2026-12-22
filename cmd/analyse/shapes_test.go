package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"gehoer/internal/drill"
)

// The page has a name for all that the game has, and the same one, but
// for the octave, which the game calls rein.
func TestEveryIntervalHasItsName(t *testing.T) {
	game := drill.Shapes[drill.KindInterval]
	if len(intervalNames) != len(game) ||
		len(intervalShort) != len(game) {
		t.Fatalf("%d names, %d short ones, want %d",
			len(intervalNames), len(intervalShort), len(game))
	}
	seen := map[string]bool{}
	for i, shape := range game {
		if strings.TrimPrefix(shape.Name, "rein ") !=
			strings.TrimPrefix(intervalNames[i], "rein ") {
			t.Errorf("%d is %s, in the game %s", i,
				intervalNames[i], shape.Name)
		}
		if seen[intervalShort[i]] {
			t.Errorf("two are %s", intervalShort[i])
		}
		seen[intervalShort[i]] = true
	}
	for kind, names := range map[drill.Kind][]string{
		drill.KindChord: chordNames, drill.KindScale: scaleNames,
	} {
		if len(names) != len(drill.Shapes[kind]) {
			t.Errorf("%s: %d names, want %d", kindNames[kind],
				len(names), len(drill.Shapes[kind]))
		}
	}
}

// Every screen the game can send has a name in Norwegian. The list is
// read from the source, since the game itself needs a window.
func TestEveryScreenHasAName(t *testing.T) {
	source, err := os.ReadFile("../../internal/game/funnel.go")
	if err != nil {
		t.Fatal(err)
	}
	screens := regexp.MustCompile(`commons\.Screen\w+:\s+"(\w+)"`).
		FindAllStringSubmatch(string(source), -1)
	if len(screens) < 10 {
		t.Fatalf("found only %d screens", len(screens))
	}
	for _, screen := range screens {
		if screenNames[screen[1]] == "" {
			t.Errorf("%s has no name", screen[1])
		}
	}
}
