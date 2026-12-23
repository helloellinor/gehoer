package game

import (
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Every kind of question has its spacing, rhythm too, though it sets no
// notes on this staff: a kind without one would stop the game.
func TestNoteSpacing(t *testing.T) {
	for kind, want := range map[drill.Kind]float32{
		drill.KindInterval: 130, drill.KindChord: 92,
		drill.KindScale: 64, drill.KindDegree: 130,
		drill.KindRhythm: 0} {
		if got := noteSpacing(kind); got != want {
			t.Errorf("kind %v: %v, want %v", kind, got, want)
		}
	}
}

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
