package material

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// TestBakeNameAsBefore: a sugar key names its baked picture as it did
// before its fields were exported, so the baked pictures are found.
func TestBakeNameAsBefore(t *testing.T) {
	k := SugarKey{Colour: rl.NewColor(1, 2, 3, 4), Filled: true,
		Flags: 2, Satin: "gull"}
	want := "{c:{R:1 G:2 B:3 A:4} filled:true heart:false star:false" +
		" flame:false core:false gear:false note:false metal:false" +
		" bevelled:false blend:false flags:2 hub:false night:false" +
		" emboss:false satin:gull}"
	if got := k.bakeName(); got != want {
		t.Errorf("got %s", got)
	}
}

// The metal's mark stands last in every baked picture's name. It changes
// when the metal does, and then the pictures must be baked again: until
// they are, the game works every one of them out.
func TestMetalMark(t *testing.T) {
	want := "candy-1-m72g.14.35"
	if got := MarkMetal("candy-1"); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
