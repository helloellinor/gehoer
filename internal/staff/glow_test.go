package staff

import (
	"testing"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A note of the way home shines in its own colour while it shows, and
// more as it is struck; the lightest gold shines in the deep one.
func TestWayGlow(t *testing.T) {
	faded := func(c rl.Color, a uint8) rl.Color {
		c.A = a
		return c
	}
	for _, c := range []struct {
		name   string
		color  rl.Color
		strike float32
		want   rl.Color
		size   float32
	}{
		{"gone", faded(look.Star, 0), 0, faded(look.Star, 0), 1.2},
		{"at rest", look.Star, 0, faded(look.Star, 114), 1.2},
		{"struck", look.Star, 1, faded(look.Star, 216), 1.6},
		{"the lightest", look.StarLight, 0,
			faded(look.StarDeep, 114), 1.2},
	} {
		got := wayGlow(c.color, c.strike)
		if got.Color != c.want || got.Size != c.size {
			t.Errorf("%s: %v, want %v and %v", c.name, got,
				c.want, c.size)
		}
	}
}
