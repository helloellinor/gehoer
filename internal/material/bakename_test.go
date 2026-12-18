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
