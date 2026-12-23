package notation

import (
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// orderRecorder is a Renderer that draws nothing: it notes how thick each
// line was and which glyph was asked for, in the order they came.
type orderRecorder struct {
	Renderer // the calls these tests do not make
	lines    []float32
	glyphs   []rune
	order    []string
}

func (r *orderRecorder) DrawLine(_, _ rl.Vector2, thick float32,
	_ rl.Color) {
	r.lines = append(r.lines, thick)
	r.order = append(r.order, "line")
}

func (r *orderRecorder) DrawGlyph(_ rl.Font, g rune, _ rl.Vector2,
	_ float32, _ rl.Color) {
	r.glyphs = append(r.glyphs, g)
	r.order = append(r.order, "glyph")
}

func line(thick float32) LineCommand {
	return NewLineCommand(rl.Vector2{}, rl.Vector2{X: 1}, thick, black)
}

// What is put in the buffer first is drawn first. The order matters:
// a note's head must cover the staff line, never the other way round.
func TestBufferDrawsInOrder(t *testing.T) {
	b := NewCommandBuffer()
	b.AddCommand(line(1))
	b.AddCommand(NewGlyphCommand(rl.Font{}, 'x', rl.Vector2{}, 10,
		black))
	b.AddCommand(line(2))
	var r orderRecorder
	b.Execute(&r)
	if want := []string{"line", "glyph", "line"}; !slices.Equal(
		r.order, want) {
		t.Errorf("drawn in the order %v, want %v", r.order, want)
	}
	if want := []float32{1, 2}; !slices.Equal(r.lines, want) {
		t.Errorf("lines drawn in the order %v, want %v", r.lines, want)
	}
}

// Execute leaves the buffer as it is: the same music can be drawn again.
// Clear empties it, so one frame's notes do not stay into the next.
func TestClearEmptiesTheBuffer(t *testing.T) {
	b := NewCommandBuffer()
	b.AddCommand(line(1))
	var twice orderRecorder
	b.Execute(&twice)
	b.Execute(&twice)
	if len(twice.lines) != 2 {
		t.Errorf("drawn %d times, want 2", len(twice.lines))
	}
	b.Clear()
	var after orderRecorder
	b.Execute(&after)
	if len(after.order) != 0 {
		t.Errorf("a cleared buffer drew %v", after.order)
	}
	b.AddCommand(line(3))
	b.Execute(&after)
	if want := []float32{3}; !slices.Equal(after.lines, want) {
		t.Errorf("after Clear and one more: %v, want %v",
			after.lines, want)
	}
}
