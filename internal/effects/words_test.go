package effects

import (
	"math"
	"testing"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A word is written once for each copy of its outline, all as far from it
// as the outline is thick, and last itself, in its own colour.
func TestEdged(t *testing.T) {
	const thick = 2
	var at []rl.Vector2
	var inks []rl.Color
	Edged(10, 20, thick, look.Star, func(x, y float32, c rl.Color) {
		at = append(at, rl.NewVector2(x-10, y-20))
		inks = append(inks, c)
	})
	last := len(at) - 1
	if last != len(ring) {
		t.Fatalf("written %d times, want %d", last+1, len(ring)+1)
	}
	for i, d := range at[:last] {
		far := math.Hypot(float64(d.X), float64(d.Y))
		if math.Abs(far-thick) > 0.001 {
			t.Errorf("copy %d is %.3f off, want %d", i, far, thick)
		}
		if inks[i] != look.Ink {
			t.Errorf("copy %d is %v, want the ink", i, inks[i])
		}
	}
	if at[last] != (rl.Vector2{}) || inks[last] != look.Star {
		t.Errorf("last at %v in %v, want the word",
			at[last], inks[last])
	}
}

// The outline follows the size of the letters.
func TestOutlineOf(t *testing.T) {
	a, b := float64(OutlineOf(30)), float64(OutlineOf(90))
	if a <= 0 || math.Abs(b-3*a) > 0.001 {
		t.Errorf("%v at 30 and %v at 90, want three times", a, b)
	}
}

// A fading outline is never stronger than its word: all the copies, one
// over another, are as faint.
func TestOutlineFades(t *testing.T) {
	for _, a := range []uint8{0, 60, 128, 200, 255} {
		c := look.Blue
		c.A = a
		edge := outlineInk(c)
		clear := math.Pow(1-float64(edge.A)/255, float64(len(ring)))
		if all := 255 * (1 - clear); all > float64(a)+1 {
			t.Errorf("a word of %d has an outline of %.0f", a, all)
		}
		if edge.A = 255; edge != look.Ink {
			t.Errorf("at %d the outline is %v, not the ink",
				a, edge)
		}
	}
}

// Pieces of one colour share a plate, and a new colour begins a new one.
func TestPlateRun(t *testing.T) {
	gold, blue := piece{ink: look.Star}, piece{ink: look.Blue}
	for _, c := range []struct {
		word []piece
		want int
	}{
		{[]piece{gold}, 1},
		{[]piece{gold, gold, gold}, 3},
		{[]piece{gold, blue, blue}, 1},
	} {
		if n := plateRun(c.word); n != c.want {
			t.Errorf("%d share the first plate, want %d", n, c.want)
		}
	}
}

// The letters on a plate are the text colour that goes with it, as faint
// as the plate; a colour that is none of the logo's gets no plate.
func TestPlateInk(t *testing.T) {
	for _, plate := range rainbow {
		want, _ := look.OnLogo(plate)
		plate.A, want.A = 90, 90
		if ink := plateInk(plate); ink != want {
			t.Errorf("on %v: %v, want %v", plate, ink, want)
		}
		if !platable([]piece{{ink: plate}}) {
			t.Errorf("%v gets no plate", plate)
		}
	}
	if platable([]piece{{ink: look.Star}, {ink: look.Muted}}) {
		t.Error("grey gets a plate")
	}
}

// A plate reaches equally far out on every side of the capitals.
func TestPlateRect(t *testing.T) {
	r, _ := plateRect(100, 300, 50, 40, 60)
	left, right := 100-r.X, r.X+r.Width-300
	top, foot := 50-r.Y, r.Y+r.Height-90
	for _, air := range []float32{right, top, foot} {
		if left <= 0 || math.Abs(float64(air-left)) > 0.001 {
			t.Errorf("air %v, %v, %v, %v; want the same",
				left, right, top, foot)
			break
		}
	}
}
