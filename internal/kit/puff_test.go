package kit

import (
	"image/color"
	"slices"
	"testing"
)

// halve makes four pixels into one. A clear pixel has no colour to give:
// red beside nothing becomes a thinner red, never a darker one, or every
// letter would have a dirty edge.
func TestHalveKeepsTheColourAtAnEdge(t *testing.T) {
	red, none := color.RGBA{200, 0, 0, 255}, color.RGBA{}
	px, w, h := halve([]color.RGBA{
		red, none, red, red,
		none, none, red, red,
	}, 4, 2)
	want := []color.RGBA{{200, 0, 0, 64}, red}
	if w != 2 || h != 1 || !slices.Equal(px, want) {
		t.Errorf("%v, %d × %d, want %v, 2 × 1", px, w, h, want)
	}
}
