package game

import (
	"math"
	"testing"

	"gehoer/internal/look"
)

// What slides is as far on its way after a quarter of a second however
// often the screen is drawn, and goes at sixty frames a second as fast
// as it always has: a share of speed/60 of what is left, each frame.
func TestGlideKeepsTime(t *testing.T) {
	was := look.FrameSeconds
	defer func() { look.FrameSeconds = was }()

	left := func(speed float32, hertz int) float64 {
		look.FrameSeconds = func() float32 {
			return 1 / float32(hertz)
		}
		way := 1.0
		for range hertz / 4 {
			way *= 1 - float64(glide(speed))
		}
		return way
	}
	for _, speed := range []float32{9, 12, 25} { // the score, the band
		want := math.Pow(1-float64(speed)/60, 15)
		for _, hertz := range []int{20, 60, 120, 240} {
			got := left(speed, hertz)
			if math.Abs(got-want) > 1e-4 {
				t.Errorf("speed %v, %d Hz: %.5f left, not %.5f",
					speed, hertz, got, want)
			}
		}
	}

	// a window that rested, and a speed faster than a frame: there at
	// once, never past it
	look.FrameSeconds = func() float32 { return 5 }
	if g := glide(12); g < 0.999 || g > 1 {
		t.Errorf("after five seconds %v of the way, want all", g)
	}
	look.FrameSeconds = func() float32 { return 1.0 / 60 }
	if g := glide(90); g != 1 {
		t.Errorf("at speed 90 %v of the way in a frame, want all", g)
	}
	look.FrameSeconds = func() float32 { return 0 }
	if g := glide(12); g != 0 {
		t.Errorf("in no time %v of the way, want none", g)
	}
}
