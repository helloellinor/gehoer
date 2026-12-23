package material

import (
	"testing"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The face of a button in one of the logo's colours is the logo's colour
// to the value, as it stands on the screen: the shape's shade is laid
// over what is drawn, in the middle of a button of every roundness, at
// rest and pressed.
func TestLogoFace(t *testing.T) {
	over := func(c, shade uint8, a uint8) uint8 {
		k := float32(a) / 255
		return uint8(float32(c)*(1-k) + float32(shade)*k + 0.5)
	}
	for name, logo := range map[string]rl.Color{
		"green": look.Right, "red": look.Wrong,
		"gold": look.Star, "blue": look.Blue,
	} {
		for _, pressed := range []bool{false, true} {
			bl := buttonLookOf(pressed)
			drawn := faceColour(logo, bl)
			for _, corner := range []int{8, 40, 72} {
				p := flatTop(bl.shadeKind, corner)
				got := rl.NewColor(over(drawn.R, p.R, p.A),
					over(drawn.G, p.G, p.A),
					over(drawn.B, p.B, p.A), 255)
				if got != logo {
					t.Errorf("%s, pressed %v, corner %d: "+
						"the face is %v, the logo's "+
						"is %v", name, pressed, corner,
						got, logo)
				}
			}
		}
	}
}

// Any other colour is darkened as before.
func TestOtherFace(t *testing.T) {
	grey := rl.NewColor(200, 200, 200, 255)
	want := look.Mix(grey, rl.Black, PressedDarken)
	if got := faceColour(grey, buttonLookOf(false)); got != want {
		t.Errorf("a grey face is %v, want %v", got, want)
	}
}

// flatTop is the shade in the middle of a button whose corners are so
// round, in half units.
func flatTop(shadeKind, corner int) rl.Color {
	key := buttonKey{edge: 2 * buttonEdge, shadeKind: shadeKind,
		c: [4]int{corner, corner, corner, corner}}
	side := (corner + 4) * 2
	return buttonShadePixels(key, side, side)[side*side/2+side/2]
}
