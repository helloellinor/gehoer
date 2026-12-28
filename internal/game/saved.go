package game

import (
	"fmt"
	"strings"

	"gehoer/internal/commons"
	"gehoer/internal/drill"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// copySaved copies what is saved the first time this build starts, and
// before that puts a copy back when a developer wishes so (drill.Copies).
// It is called before anything saved is read. Whatever goes wrong is told
// in the log, and the game starts.
func copySaved() {
	build := strings.TrimSpace(Version + " " + Commit)
	if build == "" && platform.Build != nil {
		build = platform.Build()
	}
	if build == "" {
		return // go run, the tools and the tests
	}
	// Go's own log goes nowhere on Android; raylib's does
	tell := func(what error) {
		rl.TraceLog(rl.LogWarning, "%s",
			fmt.Errorf("GEHOER: %w", what).Error())
	}
	copies, err := drill.SavedCopies()
	if err != nil {
		return // nothing is saved here either
	}
	wish := ""
	if platform.RestoreWish != nil {
		wish = platform.RestoreWish()
	}
	if wish != "" && wish != "list" {
		done, err := copies.RestoreOnce(wish)
		if err != nil {
			tell(fmt.Errorf("copy %s not put back: %w", wish, err))
		} else if done {
			tell(fmt.Errorf("copy %s is put back", wish))
		}
	}
	if err := copies.Keep(build); err != nil {
		tell(err)
	}
	if wish == "list" {
		all, _ := copies.List()
		for _, s := range all {
			tell(fmt.Errorf("copy %s, %d points, before %s",
				s.ID, s.XP, s.Before))
		}
	}
}

// takeSaved lets the platform put progress that has come from the player's
// account in place of what is saved, and reads it. Only between two
// rounds, at home or in the list of lessons: a round under way is never
// changed. The language stays as it is until the next start.
func (g *Game) takeSaved() {
	if platform.TakeSaved == nil || g.Screen != commons.ScreenHome &&
		g.Screen != commons.ScreenProgram || !platform.TakeSaved() {
		return
	}
	g.Progress.Reload()
	g.Cards.Reload()
	buzzOff = g.Progress.BuzzOff
	g.readAnswers()
	g.scheduleReminder()
}
