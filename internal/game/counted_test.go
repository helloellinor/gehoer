package game

import (
	"fmt"
	"gehoer/internal/drill"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// countedOffTheQuestion: a right answer in Tonestige and in Faste
// forteikn counts toward the daily goal, as one in a lesson does
// (Sak 246). It needs a window, which raylib opens on the main thread
// only, so TestMain runs it; it returns what went wrong, or "".
func countedOffTheQuestion() string {
	home, _ := os.MkdirTemp("", "counted")
	defer os.RemoveAll(home)
	oldHome := os.Getenv("HOME")
	wd, _ := os.Getwd()
	os.Setenv("HOME", home) // a progress of its own
	defer os.Setenv("HOME", oldHome)
	os.Chdir("../..") // the assets lie at the project's root
	defer os.Chdir(wd)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(1200, 800, "counted")
	defer rl.CloseWindow()
	FitScreen()
	f := new(fakePlatform)
	g := New(f.Platform())
	if len(f.reminders) != 1 {
		return fmt.Sprintf("New set the reminder %d times, want once",
			len(f.reminders))
	}
	// never heard: the user may be playing on this Mac (Sak 269)
	if rl.SetMasterVolume(0); rl.GetMasterVolume() != 0 {
		return "the sound would be heard"
	}
	g.Progress.RollDay() // the day's head start given, so one is one
	g.Progress.StreakLast = drill.Today()

	for p, pr := range g.Programs {
		if pr.Step {
			g.startStep(p, 0)
		}
	}
	before := g.Progress.GoalDone
	step := &g.ladderPage.Question
	g.ladderPage.Answer(step.IsHalf()) // the right answer
	if g.Progress.GoalDone != before+1 || step.Right != 1 {
		return fmt.Sprintf("Tonestige: goal %d → %d, right %d",
			before, g.Progress.GoalDone, step.Right)
	}

	for p, pr := range g.Programs {
		if pr.KeySigs {
			g.startKeySig(p, 0)
		}
	}
	before = g.Progress.GoalDone
	key := &g.signaturePage.Question
	g.signaturePage.Answer(key.Place, key.Minor) // the right one
	if g.Progress.GoalDone != before+1 {
		return fmt.Sprintf("Faste forteikn: goal %d → %d", before,
			g.Progress.GoalDone)
	}
	before = g.Progress.GoalDone
	g.signaturePage.Ask()
	g.signaturePage.Answer((key.Place+1)%12, false) // a wrong one
	if g.Progress.GoalDone != before {
		return "Faste forteikn: a wrong answer counted toward the goal"
	}
	return ""
}
