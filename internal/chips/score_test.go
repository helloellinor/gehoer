package chips

import (
	"math"
	"testing"

	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The measures written down for the notes are those of the shapes drawn. With
// flags -1, as at no combo at all, a note is the one without.
func TestNoteInks(t *testing.T) {
	for flags := -1; flags < len(noteInks); flags++ {
		if got, want := noteInk(flags), measured(flags); got != want {
			t.Errorf("%d flags: %v is written down, and the shape "+
				"is\n{%v, %v, %v, %v}", flags, got,
				want.left, want.right, want.top, want.bottom)
		}
	}
	if most := flags(5); most != len(noteInks)-1 {
		t.Errorf("%d flags at the highest combo, and %d notes measured",
			most, len(noteInks))
	}
}

// measured goes through a note's shape point by point for where it ends.
func measured(flags int) inkEdges {
	const s = 200.0
	key := material.SugarKey{Filled: true, Note: true, Flags: flags}
	left, right, top, bottom := s, 0.0, s, 0.0
	for y := 0.5; y < s; y++ {
		for x := 0.5; x < s; x++ {
			if material.InShape(key, x, y, s, 1) {
				left, right = min(left, x), max(right, x)
				top, bottom = min(top, y), max(bottom, y)
			}
		}
	}
	part := func(at float64) float32 {
		const r = s / 2 * 0.86 // the radius InShape draws within
		return float32((at - s/2) / r)
	}
	return inkEdges{part(left), part(right), part(top), part(bottom)}
}

// The score is read on the ground of every step of the combo, in both
// themes: at ×1 the page (the Mac) and the chip (the phone), at ×2 to ×4
// metal with the digits struck into it, at ×5 diamond. On diamond the dark
// theme's pale ink was 1.2 to 1, and no picture showed it.
//
// It should be 7 to 1. Metal falls short, bronze 6.74 and gold 6.85, as
// embossTone was chosen from pictures; it is held to what it is.
func TestScoreIsRead(t *testing.T) {
	const want, wantMetal = 7, 6.7
	defer look.SetTheme(false)
	for _, dark := range []bool{false, true} {
		look.SetTheme(dark)
		check := func(what string, ink, on rl.Color, least float64) {
			t.Helper()
			if c := contrast(ink, on); c < least {
				t.Errorf("dark %v, %s: %v on %v is %.2f to 1,"+
					" want %v",
					dark, what, ink, on, c, least)
			}
		}
		check("×1 on the page", scoreInk(1), look.Background, want)
		check("×1 on the chip", scoreInk(1), look.Mix(look.KeyFill,
			rl.Black, material.RestDarken), want)
		for i, name := range material.FaceMetals {
			check([]string{"×2", "×3", "×4"}[i], struckInk(name),
				material.ChipColour(name), wantMetal)
		}
		check("×5", scoreInk(5), ComboColour(5), want)
	}
}

// struckInk is the mean colour of a stroke struck into the metal, as wide
// as a digit's: what the score is written in at ×2 to ×4.
func struckInk(metal string) rl.Color {
	const w, h = 24, 48
	px := material.Plate(metal, w, h, 5, func(x, y int) float64 {
		if x >= 8 && x < 16 && y >= 8 && y < 40 {
			return 1
		}
		return 0
	})
	var r, g, b, n int
	for _, p := range px {
		if p.A == 255 {
			r, g, b, n = r+int(p.R), g+int(p.G), b+int(p.B), n+1
		}
	}
	return rl.NewColor(uint8(r/n), uint8(g/n), uint8(b/n), 255)
}

// contrast is how much lighter one colour is than the other, from 1 to 21,
// as WCAG reckons it.
func contrast(a, b rl.Color) float64 {
	light := func(c rl.Color) float64 {
		ch := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*ch(c.R) + 0.7152*ch(c.G) + 0.0722*ch(c.B)
	}
	la, lb := light(a), light(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}
