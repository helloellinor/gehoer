package game

import (
	"gehoer/internal/look"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Luck as it shows: the moods each level of luck shows in. The rules of
// luck are in internal/praise.

// luckDraw draws the r of praise.ScoreRight's luck for a right answer;
// a test puts a draw of its own in.
var luckDraw = rand.Float64

// The moods of the levels, the same wherever they show: Flott a calm
// gold that swells softly; Knallbra gold that beats once; Rått blue that
// dances; Jackpot every colour, and the picture jumps.

// moodInk is the colour of a level's mood at t seconds, for the i-th
// letter or digit: Jackpot runs through the colours of the game.
func moodInk(level int, t float64, i int) rl.Color {
	switch {
	case level >= 4:
		rainbow := []rl.Color{look.Star, look.Right, look.Blue,
			look.Wrong}
		return rainbow[(int(t*8)+i)%len(rainbow)]
	case level == 3:
		return look.Blue
	}
	return look.Star
}

// moodBeat is how much a level's mood swells (see swell).
func moodBeat(level int) float32 {
	return []float32{0.14, 0.18, 0.28, 0.3, 0.4}[min(level, 4)]
}

// moodSize is the size of the points risen from a right answer.
func moodSize(level int) float32 {
	return []float32{30, 36, 42, 50, 60}[min(level, 4)]
}
