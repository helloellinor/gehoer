package game

import (
	"gehoer/internal/effects"
	"gehoer/internal/look"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// How «Spel» is drawn: the clock and the level in the title. The lives are
// drawn by internal/chips, the board at the end of a run by
// internal/scoreboard.

// timeLeft is the share of the clock left, and its colour: blue, then
// yellow, then a beating red.
func (qn *question) timeLeft(now float64) (float64, rl.Color) {
	left := 1.0
	switch {
	case qn.answered:
		left = 0
		if qn.chosen == qn.q.Choice {
			left = 1
		}
	case now > qn.unlockAt:
		left = max(0, 1-(now-qn.unlockAt)/qn.timeLimit())
	}
	c := look.Blue // plenty of time: blue; then yellow; then a beating red
	switch {
	case left < 0.25:
		c = look.Wrong
		if !qn.answered {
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

// levelTitle is how the level's title is drawn now: its size, larger for a
// moment as a new level is said, and its colour, gold then back to ink.
func (qn *question) levelTitle(size float32, ink rl.Color) (float32,
	rl.Color) {
	if qn.mode != modeBlitz || qn.blitz.LevelAt == 0 {
		return size, ink
	}
	since := look.Seconds() - qn.blitz.LevelAt
	if since < 0 || since > 1.2 {
		return size, ink
	}
	// in Knallbra's mood: gold that beats once
	back := float32(math.Max(0, since-0.4) / 0.8)
	gold := look.Mix(effects.MoodInk(2, since, 0), ink, back)
	return size * effects.Swell(since, effects.MoodBeat(2)), gold
}
