package sound

import (
	"os"
	"testing"
)

// Every tone the game plays has a tuned recording.
func TestSampled(t *testing.T) {
	os.Chdir("..")
	for m := 36; m <= 96; m++ {
		w, ok := sampled(m)
		if !ok || w.FrameCount < sampleRate {
			t.Fatalf("tone %d: ok=%v frames=%d", m, ok, w.FrameCount)
		}
	}
}
