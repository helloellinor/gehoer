package chips

import (
	"math"

	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The praise of a quick answer (run.QuickPraise): the two balls it filled
// strike gold, one just after the other, throw a ring of small sparks, and
// cool to green. Nothing is kept from frame to frame: all of it follows
// from the time since.

const (
	shineTime  = 0.8  // how long a ball shines, seconds
	shineApart = 0.08 // the second ball after the first
	shineSwell = 0.35 // how much larger a ball is at its largest
	sparkCount = 7    // round each ball
	sparkReach = 2.1  // how far they fly, in the ball's radius
)

// ShineLasts is how long the praise shows, in seconds.
const ShineLasts = shineTime + shineApart

// drawShine draws the praise over the last two balls of the row from
// (x, cy), since seconds after it was given.
func (v View) drawShine(x, cy, r float32, since float64) {
	if v.Shone == 0 || since < 0 || since > ShineLasts {
		return
	}
	for i := range 2 {
		t := since - float64(i)*shineApart
		if t >= 0 && t <= shineTime {
			shineBall(x+r+float32(v.Pips-2+i)*3*r, cy, r, t)
		}
	}
}

// shineBall draws one ball at (cx, cy), t seconds after it struck gold.
func shineBall(cx, cy, r float32, t float64) {
	left := float32(1 - t/shineTime)
	key := material.SugarKey{Colour: look.Star, Filled: true}
	// all gold at first, then the green comes through
	material.DrawSugar(cx, cy, r*effects.Swell(t, shineSwell), key,
		rl.Fade(rl.White, min(1, 1.6*left)))

	// quick at first, then slower
	far := r * (1 + (sparkReach-1)*(1-left*left))
	size, c := r*0.1*(1+left), rl.Fade(look.Star, left)
	for i := range sparkCount {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / sparkCount)
		effects.AddSpark(cx+far*float32(sin), cy-far*float32(cos),
			size, c)
	}
}
