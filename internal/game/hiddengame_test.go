package game

import (
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// hiddenGame opens the game on platform p for a check that needs a window:
// the window hidden, the sound muted, and a home of its own to save in.
// Call done when the check is over, also when there is a fault. TestMain
// runs such checks, as raylib wants the main thread.
func hiddenGame(p Platform) (g *Game, done func(), fault string) {
	home, err := os.MkdirTemp("", "hiddengame")
	if err != nil {
		return nil, func() {}, err.Error()
	}
	oldHome := os.Getenv("HOME")
	wd, _ := os.Getwd()
	os.Setenv("HOME", home) // a progress of its own
	os.Chdir("../..")       // the assets lie at the project's root
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(1200, 800, "hidden")
	g = New(p)
	done = func() {
		applyPlatform(Platform{})
		wantsBack = false // as before a game was played
		rl.CloseWindow()
		os.Chdir(wd)
		os.Setenv("HOME", oldHome)
		os.RemoveAll(home)
	}
	// never heard: the user may be playing on this Mac (Sak 269)
	if rl.SetMasterVolume(0); rl.GetMasterVolume() != 0 {
		fault = "the sound would be heard"
	}
	return g, done, fault
}

// drawLittle makes the hidden window so small that hardly a pixel is
// painted, for the checks that are told of each thing as it is drawn and
// never look at the picture: the game asks its platform for the window's
// size, not this one. On CI, where the processor paints, most of the time
// went to pixels no one saw.
func drawLittle() { rl.SetWindowSize(16, 16) }
