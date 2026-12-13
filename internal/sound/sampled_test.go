package sound

import (
	"os"
	"testing"
)

// Every tone the game plays has a recording near it.
func TestSampled(t *testing.T) {
	os.Chdir("../..") // the assets lie at the project's root
	for m := 36; m <= 96; m++ {
		key, ratio := find(m)
		if key < 0 || ratio < 0.9 || ratio > 1.1 {
			t.Fatalf("tone %d: recording %d, ratio %.3f", m, key, ratio)
		}
	}
}
