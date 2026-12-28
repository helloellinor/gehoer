package effects

import (
	"math"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The moods, by the level of luck (praise.Luck), the same wherever they
// show: Flott and Knallbra gold; Rått blue that dances; Jackpot every
// colour, and the picture jumps.

// rainbow is asked for every letter of every frame, so it lies in a fixed
// array, made once.
var rainbow = [...]rl.Color{look.Star, look.Right, look.Blue, look.Wrong}

// MoodInk is the colour of a level's mood at t seconds, for the i-th
// letter or digit: Jackpot runs through the colours of the game.
func MoodInk(level int, t float64, i int) rl.Color {
	switch {
	case level >= 4:
		return rainbow[(int(t*8)+i)%len(rainbow)]
	case level == 3:
		return look.Blue
	}
	return look.Star
}

// Swell is how much larger a chip or a button is drawn a moment after it
// happened: up quickly, then back with a little spring. Words never swell.
func Swell(since float64, amount float32) float32 {
	const length = 0.35
	if since < 0 || since > length {
		return 1
	}
	t := float32(since / length)
	return 1 + amount*float32(math.Sin(float64(t)*math.Pi))*(1-t*0.5)
}

// Grow scales a rectangle about its middle.
func Grow(r rl.Rectangle, f float32) rl.Rectangle {
	w, h := r.Width*f, r.Height*f
	return rl.NewRectangle(r.X-(w-r.Width)/2, r.Y-(h-r.Height)/2, w, h)
}
