package game

import (
	"fmt"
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
	shapes := windowShapes()
	now := shapes[0]
	p := new(fakePlatform).Platform()
	p.WindowSize = func() (float32, float32) { return now.w, now.h }
	p.Cutout = func() [4]float32 { return now.hole }
	g, done, fault := hiddenGame(p)
	defer done()
	if fault != "" {
		return fault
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
				seen[g.macLayoutNow().Cols] = true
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
	return pointsFollowWindow(g, shapes, func(s windowShape) { now = s })
}

// pointsFollowWindow gives the window, by reshape, a new shape while points
// just won are shown, and in the very frame they are won: they stand at the
// score, wherever it has moved. It returns what went wrong, or "".
func pointsFollowWindow(g *Game, shapes []windowShape,
	reshape func(windowShape)) string {
	atScore := func(when string) string {
		for _, p := range g.stage.Popups {
			if p.Big {
				continue
			}
			want, _ := g.pointsPlace(p.Text, look.Seconds())
			if got := rl.NewVector2(p.X, p.Y); got != want {
				return fmt.Sprintf("points won %s stand at "+
					"%v, the score wants them at %v",
					when, got, want)
			}
			return ""
		}
		return "no points shown, won " + when
	}
	frame := func(s windowShape, act func()) { // as Run has it
		reshape(s)
		FitScreen()
		g.beforeFrame()
		act()
		g.Tick()
	}
	for i, s := range shapes {
		next := shapes[(i+1)%len(shapes)]
		frame(s, func() { PreviewGame(g) })
		frame(s, func() { PreviewGameRight(g) })
		frame(next, func() {})
		if e := atScore("in " + s.name + ", before " +
			next.name); e != "" {
			return e
		}
		frame(s, func() { PreviewGame(g) })
		frame(next, func() { PreviewGameRight(g) })
		if e := atScore("as " + s.name + " became " +
			next.name); e != "" {
			return e
		}
	}
	return ""
}

// keptIsRight compares the answers as they are kept with the same worked
// out with nothing kept, and says how they differ, or "".
func keptIsRight(g *Game) string {
	kept, cols := places(g.buttons), g.macLayoutNow().Cols
	g.layouts = layouts{}
	if want := g.macLayoutNow().Cols; cols != want {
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
