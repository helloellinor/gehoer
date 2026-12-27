package chips

import (
	"strconv"

	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// What is counted in balls and hearts, with r the radius of each: on a
// phone and on the Mac alike, in their own sizes.

// PipsWidth is how wide the level's balls are, half a ball between them.
func PipsWidth(r float32) float32 { return run.PipsPerLevel*3*r - r }

// DrawPips draws the balls of this level from (x, cy).
func (v View) DrawPips(x, cy, r float32) {
	for i := range run.PipsPerLevel {
		material.DrawSugarBall(x+r+float32(i)*(2*r+r), cy, r,
			look.Right, i < v.Pips)
	}
	v.drawShine(x, cy, r, look.Seconds()-v.Shone)
}

// heartsWidth is how wide the lives are.
func heartsWidth(r float32) float32 { return run.MaxLives*(2*r+10) - 10 }

// drawHearts draws the lives from (x, cy) to the right; the one just lost
// swells and fades.
func (v View) drawHearts(x, cy, r float32, now float64) {
	for i := range run.MaxLives {
		hx := x + r + float32(i)*(2*r+10)
		f := float32(1)
		if i == v.Lives-1 && v.Lives > 1 {
			f = effects.Swell(now-v.Gained, 0.06)
		}
		material.DrawSugarHeart(hx, cy, r*f, look.Wrong, i < v.Lives)
		if i == v.Lives && now-v.Lost < 0.5 {
			// over its empty glass
			t := float32((now - v.Lost) / 0.5)
			material.DrawSugar(hx, cy, r*(1+0.8*t),
				material.SugarKey{Colour: look.Wrong,
					Filled: true, Heart: true},
				rl.NewColor(255, 255, 255, uint8(255*(1-t))))
		}
	}
}

// Free practice has no end to count down to: it tallies instead, a green
// ball and the answers right, a red one and the answers wrong.

// tallyWidth is how wide the tally is, with digits of the given size.
func (v View) tallyWidth(r, size float32) float32 {
	right, wrong := strconv.Itoa(v.Right), strconv.Itoa(v.Wrong)
	return 2*(2*r+10) + v.WidthIn(v.DigitFont, right, size) + 22 +
		v.WidthIn(v.DigitFont, wrong, size)
}

// drawTally draws the tally from x, its middle at cy.
func (v View) drawTally(x, cy, r, size float32) {
	ts := look.TextScale()
	for _, t := range []struct {
		n int
		c rl.Color
	}{{v.Right, look.Right}, {v.Wrong, look.Wrong}} {
		s := strconv.Itoa(t.n)
		material.DrawSugarBall(x+r, cy, r, t.c, true)
		v.Digits(s, x+2*r+10, cy-size*ts/2, size, look.Ink)
		x += 2*r + 10 + v.WidthIn(v.DigitFont, s, size) + 22
	}
}
