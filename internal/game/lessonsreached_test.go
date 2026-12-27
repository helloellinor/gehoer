package game

// Every lesson can be reached: it is open from the start, or it opens when
// the one before it is played through with every answer right. A page that
// saves no score once kept its later lessons locked for good. Rhythm is
// played in internal/rhythm (TestLessonsReached). It needs a window, and
// TestMain makes it.

import (
	"fmt"
	"testing"

	"gehoer/internal/commons"
)

// lessonsReachedMade is what TestMain found wrong.
var lessonsReachedMade []string

// makeLessonsReached plays each program from its start, nothing saved.
func makeLessonsReached() []string {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return []string{fault}
	}
	c := &checker{tr: tr, g: tr.g}
	for p, program := range c.g.Programs {
		if c.g.rhythmAt(p) {
			continue
		}
		c.name, c.tr.name = program.ID, program.ID
		c.tr.fresh()
		for n := 1; n < len(program.Lessons); n++ {
			if c.g.LessonOpen(p, n) {
				continue
			}
			c.name = fmt.Sprintf("%s, lesson %d", program.ID, n+1)
			c.playThrough(p, n-1)
			if !c.g.LessonOpen(p, n) {
				c.wrongf("locked, with the one before it played")
			}
		}
	}
	return c.found
}

// goingBack is a page's frame with the way back pressed.
type goingBack struct{ pageFrame }

func (goingBack) BackPressed() bool { return true }

// playThrough plays lesson n of program p to its end, every answer right.
// The two pages that have no end are left after twenty.
func (c *checker) playThrough(p, n int) {
	const enough = 20
	g := c.g
	back := goingBack{pageFrame{menuFrame{&g.core}, g}}
	g.startLesson(p, n)
	switch g.Screen {
	case commons.ScreenExercise:
		for range g.q.lesson.Questions {
			g.q.unlockAt = 0
			g.answer(g.q.Choice)
			g.next()
		}
		if g.Screen != commons.ScreenResult {
			c.wrongf("the lesson before it has no end")
		}
	case commons.ScreenStep:
		page := &g.ladderPage
		for range enough {
			page.Answer(page.Question.IsHalf())
			page.Ask()
		}
		was := page.Frame
		page.Frame = back
		page.Update()
		page.Frame = was
	case commons.ScreenKeySig:
		page := &g.signaturePage
		for range enough {
			page.Answer(page.Question.Place, page.Question.Minor)
			page.Ask()
		}
		was := page.Frame
		page.Frame = back
		page.Update()
		page.Frame = was
	default:
		c.wrongf("no way to play screen %d", g.Screen)
	}
}

// TestLessonsReached tells what makeLessonsReached found.
func TestLessonsReached(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the pages need a window: " + windowSkip)
	}
	for _, w := range lessonsReachedMade {
		t.Error(w)
	}
}
