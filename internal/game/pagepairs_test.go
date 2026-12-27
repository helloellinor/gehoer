package game

// The question's kind and the lesson's choices belong together: a choice
// is a place in the kind's own list of shapes (drill.Shapes). Faste
// forteikn once set the kind and kept the choices of the page before.
// After free practice of all twelve intervals the Mac then looked for the
// twelfth of eleven scales, and the game fell over.
//
// The question's own page always sets both. So this check opens the pages
// that are not its own, each after every kind of question, and lays them
// out and draws them. It needs a window, and TestMain makes it.

import (
	"slices"
	"testing"

	"gehoer/internal/drill"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// opening is one way into a page that asks something.
type opening struct {
	name string
	open func(g *Game)
}

// questionOpenings are the ways into the question's page: Spel, the
// Vekeprøve, and free practice, once for each kind it asks.
func questionOpenings(g *Game) []opening {
	all := []opening{
		{"Spel", (*Game).startBlitz},
		{"the Vekeprøve", PreviewWeeklyTest},
	}
	type asked struct {
		kind   drill.Kind
		circle bool
	}
	seen := map[asked]bool{{kind: drill.KindRhythm}: true}
	for i, group := range g.Groups {
		a := asked{group.Kind, group.Circle}
		if len(group.Programs) == 0 || seen[a] {
			continue
		}
		seen[a] = true
		all = append(all, opening{"free practice, " + group.Title,
			func(g *Game) {
				g.Group = i
				g.startLesson(-1, 0)
			}})
	}
	return all
}

// ownOpenings are the ways into the pages of their own: the tone ladder,
// the key signatures and a rhythm.
func ownOpenings(g *Game) []opening {
	var all []opening
	rhythm := false
	for p, program := range g.Programs {
		if g.rhythmAt(p) {
			if rhythm {
				continue // one stands for them all
			}
			rhythm = true
		} else if !program.Step && !program.KeySigs &&
			!program.ScaleSteps {
			continue
		}
		all = append(all, opening{program.ID,
			func(g *Game) { g.startLesson(p, 0) }})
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
	questions, own := questionOpenings(c.g), ownOpenings(c.g)
	if len(questions) < 5 || len(own) != 3 {
		c.name = "openings"
		c.wrongf("%d to the question's page and %d to others",
			len(questions), len(own))
	}
	for _, before := range questions {
		for _, page := range own {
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
	kind, choices := g.q.kind, slices.Clone(g.q.lesson.Choices)
	page.open(g)
	// the page has no answers of the question's: it sets neither its
	// kind nor its choices, or both
	if g.q.kind != kind && slices.Equal(g.q.lesson.Choices, choices) {
		c.wrongf("kind %d with the choices of kind %d", g.q.kind, kind)
	}
	g.staffIn(rl.Rectangle{}) // on the Mac it lays the whole page out
	g.Draw()
}

// TestPagePairs tells what makePagePairs found.
func TestPagePairs(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the pages need a window: " + windowSkip)
	}
	for _, w := range pagePairsMade {
		t.Error(w)
	}
}
