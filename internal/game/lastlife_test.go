package game

import (
	"fmt"
	"os"

	"gehoer/internal/commons"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// lastLifeTaught: the wrong answer that ends a run of the game is
// taught like any other, the difference played, and the end board
// waits for Neste; so does a question left too long on the last life.
// It needs a window, so TestMain runs it; it returns what went wrong,
// or "".
func lastLifeTaught() string {
	home, _ := os.MkdirTemp("", "lastlife")
	defer os.RemoveAll(home)
	oldHome := os.Getenv("HOME")
	wd, _ := os.Getwd()
	os.Setenv("HOME", home) // a progress of its own
	defer os.Setenv("HOME", oldHome)
	os.Chdir("../..") // the assets lie at the project's root
	defer os.Chdir(wd)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(1200, 800, "lastlife")
	defer rl.CloseWindow()
	FitScreen()
	g := New(new(fakePlatform).Platform())
	// never heard: the user may be playing on this Mac (Sak 269)
	if rl.SetMasterVolume(0); rl.GetMasterVolume() != 0 {
		return "the sound would be heard"
	}

	g.startBlitz()
	g.q.blitz.Lives, g.q.blitz.Pips = 1, 4
	g.q.unlockAt = 0
	g.answer((g.q.Choice + 1) % len(g.q.lesson.Choices)) // wrong
	switch {
	case g.q.blitz.Lives != 0:
		return "the wrong answer did not take the last life"
	case !g.comparison.playing() || g.Timeline.Empty():
		return "the last wrong answer played no difference"
	case g.q.bonus.Open():
		return "the last wrong answer started a bonus round"
	case g.juice.advanceAt != 0:
		return "the last wrong answer goes on by itself"
	}
	g.skipOn() // Neste, early
	if g.Screen != commons.ScreenGameOver {
		return "Neste after the last wrong answer did not end the run"
	}
	if got := g.board.Result.Game.Pips; got != 4 {
		return fmt.Sprintf("the board has %d balls, want 4", got)
	}

	g.startBlitz()
	g.q.blitz.Lives = 1
	g.timeOut(look.Seconds())
	switch {
	case g.Timeline.Empty():
		return "the last question left too long played nothing"
	case g.Screen != commons.ScreenExercise:
		return "the last question left too long ended the run at once"
	}
	return ""
}
