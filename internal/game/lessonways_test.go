package game

// Every lesson, opened both ways a row in the lesson list has: played, and
// by «Lytt». «Lytt» once went on as if every lesson were on the question's
// page. On Tonestige and Faste forteikn, which have pages of their own, it
// played the shapes of the lesson before, and with none before the game
// fell over. It needs a window, and TestMain makes it.

import (
	"fmt"
	"slices"
	"testing"

	"gehoer/internal/commons"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// lessonWaysMade is what TestMain found wrong.
var lessonWaysMade []string

// makeLessonWays opens every lesson both ways, in a game just opened and
// after free practice of the intervals.
func makeLessonWays() []string {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return []string{fault}
	}
	c := &checker{tr: tr, g: tr.g}
	for p, program := range c.g.Programs {
		for n := range program.Lessons {
			for _, before := range []bool{false, true} {
				for _, listen := range []bool{false, true} {
					c.lessonWay(p, n, before, listen)
				}
			}
		}
	}
	return c.found
}

// lessonWay opens lesson n of program p one way and draws it. A fall is
// told of like any other fault, so that the rest are still tried.
func (c *checker) lessonWay(p, n int, before, listen bool) {
	g := c.g
	program := g.Programs[p]
	c.name = fmt.Sprintf("%s, lesson %d, after practice %v, Lytt %v",
		program.ID, n+1, before, listen)
	c.tr.name = c.name
	defer func() {
		if r := recover(); r != nil {
			c.wrongf("fell over: %v", r)
		}
	}()
	g.q = question{}
	c.tr.fresh()
	if before {
		g.Group = 0
		g.startLesson(-1, 0)
		g.StopTones()
	}
	g.program, g.Screen = p, commons.ScreenProgram
	tones, mode := slices.Clone(g.q.Tones), g.q.mode
	if listen {
		g.startListen(p, n)
	} else {
		g.startLesson(p, n)
	}

	asks := len(program.Lessons[n].Choices) > 0 || g.rhythmAt(p)
	opened := g.Screen != commons.ScreenProgram
	switch {
	case !opened && (asks || !listen):
		c.wrongf("does not open")
	case listen && opened != program.Listens():
		c.wrongf("the list's «Lytt» and what it opens disagree")
	case !opened && !g.Timeline.Empty():
		c.wrongf("sounds, and does not open")
	case g.Screen == commons.ScreenExercise:
		if g.q.lesson.Title != program.Lessons[n].Title {
			c.wrongf("asks from %q", g.q.lesson.Title)
		}
		if listen != (g.q.mode == modeListen) {
			c.wrongf("is in mode %d", g.q.mode)
		}
		g.beforeFrame()
	case g.q.mode != mode || !slices.Equal(g.q.Tones, tones):
		// a page of its own leaves the question's page alone
		c.wrongf("shows a shape of the lesson before")
	}
	g.staffIn(rl.Rectangle{}) // on the Mac it lays the whole page out
	g.Draw()
}

// TestLessonWays tells what makeLessonWays found.
func TestLessonWays(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the pages need a window: " + windowSkip)
	}
	for _, w := range lessonWaysMade {
		t.Error(w)
	}
}
