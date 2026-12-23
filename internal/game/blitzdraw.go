package game

import (
	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/run"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// How «Spel» is drawn: the clock, the lives and the level in the title.
// The board at the end of a run is internal/scoreboard's.

// timeLeft is the share of the clock left, and its colour: blue, then
// yellow, then a beating red.
func (g *Game) timeLeft(now float64) (float64, rl.Color) {
	left := 1.0
	switch {
	case g.answered:
		left = 0
		if !g.blitz.TimedOut && g.chosen == g.q.Choice {
			left = 1
		}
	case now > g.unlockAt:
		left = max(0, 1-(now-g.unlockAt)/g.timeLimit())
	}
	c := look.Blue // plenty of time: blue; then yellow; then a beating red
	switch {
	case left < 0.25:
		c = look.Wrong
		if !g.answered {
			// it beats in the last part
			c.A = uint8(170 + 85*math.Abs(math.Sin(now*14)))
		}
	case left < 0.5:
		c = look.Star
	}
	return left, c
}

// drawTimeBar (exercise_mac.go) and drawTimeBand (exercise_touch.go)
// draw the clock.

// drawHearts draws the lives from (x, cy) to the right; the one just lost
// swells and fades.
func (g *Game) drawHearts(x, cy, r float32, now float64) float32 {
	b := g.blitz
	for i := 0; i < run.MaxLives; i++ {
		hx := x + r + float32(i)*(2*r+10)
		switch {
		case i < b.Lives:
			f := float32(1)
			if i == b.Lives-1 && b.Lives > 1 {
				f = effects.Swell(now-g.juice.gainAt, 0.06)
			}
			material.DrawSugarHeart(hx, cy, r*f, look.Wrong, true)
		case i == b.Lives && now-b.LostAt < 0.5:
			// the lost one swells and fades over its empty glass
			material.DrawSugarHeart(hx, cy, r, look.Wrong, false)
			t := float32((now - b.LostAt) / 0.5)
			material.DrawSugar(hx, cy, r*(1+0.8*t), material.SugarKey{Colour: look.Wrong, Filled: true, Heart: true}, rl.NewColor(255, 255, 255, uint8(255*(1-t))))
		default:
			material.DrawSugarHeart(hx, cy, r, look.Wrong, false)
		}
	}
	return run.MaxLives*(2*r+10) - 10
}

// levelTitle is how the level's title is drawn now: its size, larger for a
// moment as a new level is said, and its colour, gold then back to ink.
func (g *Game) levelTitle(size float32, ink rl.Color) (float32, rl.Color) {
	if g.mode != modeBlitz || g.blitz.LevelAt == 0 {
		return size, ink
	}
	since := look.Seconds() - g.blitz.LevelAt
	if since < 0 || since > 1.2 {
		return size, ink
	}
	// in Knallbra's mood: gold that beats once
	back := float32(math.Max(0, since-0.4) / 0.8)
	gold := look.Mix(effects.MoodInk(2, since, 0), ink, back)
	return size * effects.Swell(since, effects.MoodBeat(2)), gold
}
