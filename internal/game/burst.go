package game

import (
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/sound"
	"math"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Confetti and the stars that fly to the bank.

// burst throws n sparks out from (x, y).
func (g *Game) burst(x, y float32, n int, colors []rl.Color, at float64) {
	g.burstWith(x, y, n, colors, at, g.Pop)
}

// laterSound is a sound to be played when the confetti it goes with comes.
type laterSound struct {
	at   float64
	clip *sound.Clip
}

// burstWith is burst with its own sound in place of the pop.
func (g *Game) burstWith(x, y float32, n int, colors []rl.Color, at float64, clip *sound.Clip) {
	// confetti sounds as it flies: now, or when it comes; nil: quietly
	switch {
	case clip == nil:
	case at <= look.Seconds()+0.01:
		clip.Play()
	default:
		g.juice.popsAt = append(g.juice.popsAt, laterSound{at, clip})
	}
	for i := 0; i < n; i++ {
		a := rand.Float64() * 2 * math.Pi
		v := 200 + rand.Float32()*300
		g.juice.sparks = append(g.juice.sparks, spark{
			x: x, y: y,
			vx: v * float32(math.Cos(a)), vy: v*float32(math.Sin(a)) - 260,
			r: 3 + rand.Float32()*3, at: at,
			color: colors[rand.Intn(len(colors))],
		})
	}
}

// flier is a won star on its way from the note to the stars.
type flier struct {
	from, to rl.Vector2
	at       float64
}

// flightTime is how long a star takes to fly to the bank.
const flightTime = 0.7

// over reports whether the star has landed.
func (f flier) over(now float64) bool {
	return float32((now-f.at)/flightTime) >= 1
}

// drawFliers draws the stars in flight: up in an arc, larger in the middle,
// gone when they land. They come into the bank from below, never down from
// above, where they would fall behind the title (the user, 2026-12-08).
func (g *Game) drawFliers(now float64) {
	for _, f := range g.juice.fliers {
		t := float32((now - f.at) / flightTime)
		if t < 0 || f.over(now) {
			continue
		}
		e := 1 - (1-t)*(1-t) // fast off, soft landing
		// a curve bent under the bank: off on a slant, in straight from below
		cx, cy := f.to.X, (f.from.Y+f.to.Y)/2
		x := (1-e)*(1-e)*f.from.X + 2*(1-e)*e*cx + e*e*f.to.X
		y := (1-e)*(1-e)*f.from.Y + 2*(1-e)*e*cy + e*e*f.to.Y
		r := 16 + 14*float32(math.Sin(float64(t)*math.Pi))
		material.DrawSugarStar(x, y, r, true)
	}
}
