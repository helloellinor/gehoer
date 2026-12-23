package material

import (
	"image/color"
	"os"
	"slices"
	"testing"

	"gehoer/internal/bake"
)

// A metal picture has the metal's colour also where it is clear, and the
// same whether it is worked out or read from a baked file. The file holds
// only the part that is not clear, so what lies round it has to be
// coloured after the reading.
func TestBakedMetalIsNotBlackRound(t *testing.T) {
	was := GpuMetal
	GpuMetal, bake.WaitForPictures = false, true
	defer func() { GpuMetal, bake.WaitForPictures = was, false }()
	key := SugarKey{Satin: "silver", Star: true, Filled: true}

	// baked into a folder, which the game then finds as its own
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("assets/baked", 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GEHOER_BAKE", "assets/baked")
	made := satinSugarPicture(key)
	t.Setenv("GEHOER_BAKE", "")
	before := len(bake.WorkedOut())
	read := satinSugarPicture(key)
	if len(bake.WorkedOut()) != before {
		t.Fatal("worked out again, though it is baked")
	}

	if !slices.Equal(made, read) {
		t.Error("the baked picture is not the one worked out")
	}
	for i, c := range read {
		if c == (color.RGBA{}) {
			t.Fatalf("black and clear at %d, %d", i%sugarPx,
				i/sugarPx)
		}
	}
}
