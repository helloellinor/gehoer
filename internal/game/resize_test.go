package game

import (
	"fmt"
	"os"
	"slices"

	"gehoer/internal/control"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// windowShape is a window the game may be moved to: its size, and where
// the camera hole is, in its pixels.
type windowShape struct {
	name string
	w, h float32
	hole [4]float32
}

// windowShapes are gone through in turn, so each layout kept from the one
// before is wrong for the next. A Mac's window has no hole, and its canvas
// widens with it; a phone turned half round has the same size as before,
// but its hole on the other side.
func windowShapes() []windowShape {
	if !look.Touch {
		none := [4]float32{}
		return []windowShape{
			{"1200 x 800", 1200, 800, none},
			{"2400 x 800", 2400, 800, none},
			{"1500 x 800", 1500, 800, none},
			{"1200 x 800 again", 1200, 800, none},
		}
	}
	return []windowShape{
		{"lying, top left", 2392, 1080,
			[4]float32{47, 519, 90, 562}},
		{"lying, top right", 2392, 1080,
			[4]float32{2302, 519, 2345, 562}},
		{"upright", 1080, 2392,
			[4]float32{519, 47, 562, 90}},
		{"upside down", 1080, 2392,
			[4]float32{519, 2302, 562, 2345}},
		{"a small phone", 750, 1334, [4]float32{}},
	}
}

// layoutFollowsWindow gives the window a new shape in every lesson with
// answers enough to be crowded, and looks at the answers on the next frame:
// they stand as if the game had been opened in that window. It needs a
// window, so TestMain runs it; it returns what went wrong, or "".
func layoutFollowsWindow() string {
	home, _ := os.MkdirTemp("", "resize")
	defer os.RemoveAll(home)
	oldHome := os.Getenv("HOME")
	wd, _ := os.Getwd()
	os.Setenv("HOME", home) // a progress of its own
	defer os.Setenv("HOME", oldHome)
	os.Chdir("../..") // the assets lie at the project's root
	defer os.Chdir(wd)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(1200, 800, "resize")
	defer rl.CloseWindow()

	shapes := windowShapes()
	now := shapes[0]
	p := new(fakePlatform).Platform()
	p.WindowSize = func() (float32, float32) { return now.w, now.h }
	p.Cutout = func() [4]float32 { return now.hole }
	defer applyPlatform(Platform{})
	g := New(p)
	if rl.SetMasterVolume(0); rl.GetMasterVolume() != 0 {
		return "the sound would be heard"
	}

	seen := map[int]bool{} // the numbers of columns met
	for pi, program := range g.Programs {
		for li, lesson := range program.Lessons {
			if len(lesson.Choices) <= 8 {
				continue
			}
			now = shapes[0]
			FitScreen()
			g.startLesson(pi, li)
			for _, now = range shapes {
				FitScreen()
				g.syncChoiceButtons() // as Run does each frame
				seen[g.macColumns()] = true
				if e := keptIsRight(g); e != "" {
					return lesson.Title + ", " +
						now.name + ": " + e
				}
			}
		}
	}
	if !look.Touch && len(seen) < 2 {
		return fmt.Sprint("the columns were always ", seen)
	}
	return ""
}

// keptIsRight compares the answers as they are kept with the same worked
// out with nothing kept, and says how they differ, or "".
func keptIsRight(g *Game) string {
	kept, cols := places(g.buttons), g.macColumns()
	g.columnsFor = ""
	if want := g.macColumns(); cols != want {
		return fmt.Sprintf("%d columns, want %d", cols, want)
	}
	if want := places(g.choiceButtons()); !slices.Equal(kept, want) {
		return fmt.Sprintf("answers at %v, want %v", kept, want)
	}
	return ""
}

// places are where the buttons stand.
func places(bs []control.Button) []rl.Rectangle {
	out := make([]rl.Rectangle, len(bs))
	for i, b := range bs {
		out[i] = b.Rect
	}
	return out
}
