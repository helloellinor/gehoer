package game

import (
	"os"

	"gehoer/internal/commons"
	"gehoer/internal/drill"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// pencilPutOut: the pencil lit in free practice, where a press on an
// answer switches it on or off, is out in whatever is begun next. Left
// lit, no press there would answer anything.
// It needs a window, so TestMain runs it; it returns what went wrong,
// or "".
func pencilPutOut() string {
	home, _ := os.MkdirTemp("", "pencil")
	defer os.RemoveAll(home)
	oldHome := os.Getenv("HOME")
	wd, _ := os.Getwd()
	os.Setenv("HOME", home) // a progress of its own
	defer os.Setenv("HOME", oldHome)
	os.Chdir("../..") // the assets lie at the project's root
	defer os.Chdir(wd)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(1200, 800, "pencil")
	defer rl.CloseWindow()
	FitScreen()
	g := New(new(fakePlatform).Platform())
	// never heard: the user may be playing on this Mac
	if rl.SetMasterVolume(0); rl.GetMasterVolume() != 0 {
		return "the sound would be heard"
	}
	// one card to ask in gjentaking
	g.Cards.Introduce(drill.Card{
		Kind: drill.KindInterval, Shape: drill.R5})

	for _, run := range []struct {
		name  string
		begin func()
	}{
		{"Spel", g.startBlitz},
		{"gjentaking", g.startReview},
		{"a lesson", func() { g.startLesson(0, 0) }},
	} {
		g.startLesson(-1, 0)
		g.editing = true
		run.begin()
		if g.Screen != commons.ScreenExercise {
			return run.name + " asked nothing"
		}
		if g.editing {
			return "still lit in " + run.name +
				", so no press answers"
		}
	}
	return ""
}
