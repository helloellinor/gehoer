package game

import (
	"os"
	"path/filepath"
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/localization"
)

// Progress from the player's account comes in at home, and never in a
// round. What the page laid beside it, played meanwhile, comes on top.
func TestTakeSaved(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	drill.BuildShapes()
	was := platform
	t.Cleanup(func() { platform = was })

	g := new(Game).wire()
	g.Tongue = localization.Nynorsk
	g.Progress, g.Cards = drill.LoadProgress(), drill.LoadCards()
	held := g.Progress // as the pages hold it
	g.Progress.XP = 20
	g.Progress.Save()

	dir := filepath.Dir(g.Cards.LogPath)
	asked := 0
	platform = Platform{TakeSaved: func() bool {
		asked++
		for name, text := range map[string]string{
			"framgang.json":       `{"xp":300,"stars":6}`,
			"framgang.json.apart": `{"xp":20,"stars":1}`,
		} {
			err := os.WriteFile(filepath.Join(dir, name),
				[]byte(text), 0o600)
			if err != nil {
				t.Fatal(err)
			}
		}
		return asked == 1
	}}
	g.Screen = commons.ScreenExercise
	g.takeSaved()
	if asked != 0 || g.Progress.XP != 20 {
		t.Fatal("it came in the middle of a round")
	}
	version := g.Progress.Version()
	g.Screen = commons.ScreenHome
	g.takeSaved()
	if held.XP != 320 || held.Stars != 7 {
		t.Errorf("%d points, %d stars; want 320, 7", held.XP,
			held.Stars)
	}
	if held.Version() <= version {
		t.Error("the screens are not told")
	}
	again := drill.LoadProgress()
	if again.XP != 320 {
		t.Errorf("%d points at the next start, want 320", again.XP)
	}
}
