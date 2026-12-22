package look

import (
	"image/color"
	"testing"
)

// The preview takes its pictures after a few frames: with
// WaitForPictures the first asking must give the picture, never nil.
func TestBakedLaterWaits(t *testing.T) {
	WaitForPictures = true
	defer func() { WaitForPictures = false }()
	want := color.RGBA{1, 2, 3, 4}
	px := BakedLater("test-waits", 1, 1, func() []color.RGBA {
		return []color.RGBA{want}
	})
	if len(px) != 1 || px[0] != want {
		t.Fatalf("got %v, want one pixel %v", px, want)
	}
}
