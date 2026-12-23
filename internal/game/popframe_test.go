package game

import (
	"fmt"

	"gehoer/internal/look"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// popsOnTheirFrame throws confetti that is to come a little later, and
// listens frame by frame: its sound is heard in the first frame whose
// clock has reached it, once, and on every screen. A frame is Update and
// then Draw; which of the two plays it is not asked. tick moves the clock
// a frame.
func popsOnTheirFrame(g *Game, tick func()) string {
	for name, set := range map[string]func(*Game){
		"the game": (*Game).PreviewGame,
		"its end":  (*Game).PreviewGameOver,
		"home":     (*Game).PreviewHome,
	} {
		// between two frames, and on the stroke of one
		for _, wait := range []float64{0.12, 0.2, 0.33} {
			set(g)
			e := popOnItsFrame(g, wait, tick)
			if e != "" {
				return fmt.Sprint(name, ", ", wait, " s: ", e)
			}
		}
	}
	return ""
}

// popOnItsFrame does it once, with confetti that comes in wait seconds.
func popOnItsFrame(g *Game, wait float64, tick func()) string {
	clip, heard := new(sound.Clip), 0
	was := sound.Heard
	defer func() { sound.Heard = was }()
	sound.Heard = func(c *sound.Clip, _ float64) {
		if c == clip {
			heard++
		}
	}
	at := look.Seconds() + wait
	g.stage.Burst(rl.NewVector2(100, 100), 5, []rl.Color{look.Star}, at,
		clip)
	for frame := range 12 {
		tick()
		FitScreen()
		g.Update()
		g.Draw()
		want := 0
		if look.Seconds() >= at {
			want = 1
		}
		if heard != want {
			return fmt.Sprintf("frame %d: heard %d times, want %d",
				frame, heard, want)
		}
	}
	return ""
}
