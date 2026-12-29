package game

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// TestRoomForWords places a line of words, two letters wide apart, by a
// staff with one thing in the way at a time.
func TestRoomForWords(t *testing.T) {
	words := []rl.Rectangle{
		rl.NewRectangle(100, 40, 30, 30),
		rl.NewRectangle(270, 40, 30, 30),
	}
	lines := rl.NewRectangle(100, 100, 400, 80)
	room := rl.NewRectangle(100, 20, 500, 230)
	for _, c := range []struct {
		name  string
		thing rl.Rectangle
		by    rl.Vector2
	}{
		{"nothing", rl.Rectangle{}, rl.Vector2{}},
		{"a note between the letters",
			rl.NewRectangle(180, 30, 40, 70), rl.Vector2{}},
		{"the top of a clef", rl.NewRectangle(105, 65, 20, 100),
			rl.NewVector2(0, -20)},
		{"a high note", rl.NewRectangle(275, 20, 40, 80),
			rl.NewVector2(0, 180)},
		{"a note over and one under",
			rl.NewRectangle(275, 20, 40, 230),
			rl.NewVector2(221, 0)}, // past it, to the right
	} {
		taken := []rl.Rectangle{lines, c.thing}
		by, ok := roomFor(words, taken, lines, room)
		if !ok || by != c.by {
			t.Errorf("%s: moved %v, %v, not %v", c.name, by, ok,
				c.by)
		}
	}
	all := []rl.Rectangle{room}
	if by, ok := roomFor(words, all, lines, room); ok {
		t.Errorf("no room at all, and yet moved %v", by)
	}
}
