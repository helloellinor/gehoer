package game

// The question's kind and the lesson's choices belong together: a choice
// is a place in the kind's own list of shapes (drill.Shapes). Faste
// forteikn once set the kind and kept the choices of the page before.
// After free practice of all twelve intervals the Mac then looked for the
// twelfth of eleven scales, and the game fell over.
//
// So this check opens every page after every other, and lays it out. It
// needs a window, and TestMain makes it.

import (
	"slices"
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/drill"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// opening is one way into a page that asks or shows something.
type opening struct {
	name string
	open func(g *Game)
}

// openings are all of them: free practice of every group, the last lesson
// of every program, asked and listened to, and what has no program.
func openings(g *Game) []opening {
	all := []opening{
		{"Spel", (*Game).startBlitz},
		{"the Vekeprøve", (*Game).PreviewWeeklyTest},
		{"gjentaking", func(g *Game) {
			g.PreviewRecord() // cards that are due
			g.PreviewReview()
		}},
	}
	for i, group := range g.Groups {
		if len(group.Programs) == 0 {
			continue // no exercises
		}
		all = append(all, opening{"free practice, " + group.Title,
			func(g *Game) {
				g.Group = i
				g.startLesson(-1, 0)
			}})
	}
	for p, program := range g.Programs {
		last := len(program.Lessons) - 1
		all = append(all, opening{"lesson, " + program.ID,
			func(g *Game) { g.startLesson(p, last) }})
		if program.Step || program.KeySigs {
			continue // nothing to listen to
		}
		all = append(all, opening{"listening, " + program.ID,
			func(g *Game) { g.startListen(p, last) }})
	}
	return all
}

// pagePairsMade is what TestMain found wrong.
var pagePairsMade []string

// makePagePairs runs the check in one window.
func makePagePairs() []string {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return []string{fault}
	}
	c := &checker{tr: tr, g: tr.g}
	all := openings(c.g)
	for _, before := range all {
		for _, page := range all {
			c.name = page.name + " after " + before.name
			tr.name = c.name
			c.pagePair(before, page)
		}
	}
	return c.found
}

// pagePair opens one page after another. A fall is told of like any other
// fault, so that the rest are still tried.
func (c *checker) pagePair(before, page opening) {
	defer func() {
		if r := recover(); r != nil {
			c.wrongf("fell over: %v", r)
		}
	}()
	g := c.g
	c.tr.fresh()
	before.open(g)
	kind, choices := g.kind, slices.Clone(g.lesson.Choices)
	page.open(g)

	shapes := len(drill.Shapes[g.kind])
	for _, s := range g.lesson.Choices {
		if s >= shapes {
			c.wrongf("choice %d of kind %d, which has %d shapes",
				s, g.kind, shapes)
			break
		}
	}
	g.staffIn(rl.Rectangle{}) // on the Mac it lays the whole page out
	if g.Screen == commons.ScreenExercise {
		return // it set both
	}
	// a page of its own has no answers here: it sets neither, or both
	if g.kind != kind && slices.Equal(g.lesson.Choices, choices) {
		c.wrongf("kind %d with the choices of kind %d", g.kind, kind)
		return
	}
	g.Draw()
}

// TestPagePairs tells what makePagePairs found.
func TestPagePairs(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the pages need a window: " + windowSkip)
	}
	const most = 20 // the first say it all
	for i, w := range pagePairsMade {
		if i == most {
			t.Errorf("and %d more", len(pagePairsMade)-most)
			break
		}
		t.Error(w)
	}
}
