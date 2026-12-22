package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// layoutToolMovesParts moves every part the layout tool finds on home and
// on the exercise screen, draws the screen again, and reads what the tool
// saves: each part stands as far from where it stood as it was moved. It
// needs a window, so TestMain runs it; it returns what went wrong, or "".
func layoutToolMovesParts() string {
	g, done, fault := hiddenGame(new(fakePlatform).Platform())
	defer done()
	if fault != "" {
		return fault
	}
	dir, err := os.MkdirTemp("", "arrange")
	if err != nil {
		return err.Error()
	}
	defer os.RemoveAll(dir)
	oldDir, pointer := ArrangeDir, look.Pointer
	Arranging, ArrangeDir = true, dir
	look.Pointer = func() rl.Vector2 { return rl.NewVector2(-1, -1) }
	defer func() {
		Arranging, ArrangeDir, look.Pointer = false, oldDir, pointer
		clear(nudges)
		clear(seen)
		clear(shown)
	}()
	FitScreen()

	// frame draws the screen as the loop does, and reads what is saved
	frame := func() (map[string]arrangedPart, error) {
		g.syncChoiceButtons()
		g.Tick()
		g.Draw()
		g.SaveArrangement()
		file := "flytt-" + orientation() + ".json"
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			return nil, err
		}
		var saved struct {
			Parts map[string]arrangedPart `json:"delar"`
		}
		err = json.Unmarshal(data, &saved)
		return saved.Parts, err
	}
	for _, s := range []struct {
		name string
		set  func(g *Game)
		part string // one that is there to be moved
	}{
		{"home", (*Game).PreviewHome, homePart},
		{"exercise", (*Game).PreviewLesson, exercisePart},
	} {
		s.set(g)
		clear(nudges)
		frame() // what the screen before left
		before, err := frame()
		if err != nil {
			return s.name + ": " + err.Error()
		}
		if _, ok := before[s.part]; s.part != "" && !ok {
			return fmt.Sprintf("%s: no %s among %d parts",
				s.name, s.part, len(before))
		}
		for part, was := range before {
			if part == "kamera" {
				continue // the hole is no part to move
			}
			clear(nudges)
			SetNudge(orientation()+"/"+part, rl.NewVector2(7, 5))
			after, err := frame()
			if err != nil {
				return s.name + ": " + err.Error()
			}
			now := after[part]
			dx, dy := now.At[0]-was.At[0], now.At[1]-was.At[1]
			if now.Moved != [2]float32{7, 5} ||
				max(dx-7, 7-dx, dy-5, 5-dy) > 0.01 {
				return fmt.Sprintf("%s: %s, moved 7, 5, "+
					"is saved as %v from %v",
					s.name, part, now, was)
			}
		}
	}
	return ""
}
