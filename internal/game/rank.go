package game

import (
	"fmt"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// How far a run has come, as it shows. (The rank's line is
// internal/commons'.)

// drawLevelPips shows the right answers of this level as dots from
// (x, cy). It returns the width.
func (g *Game) drawLevelPips(x, cy, r float32) float32 {
	done := g.blitz.LevelRights
	for i := 0; i < run.RightPerLevel; i++ {
		p := rl.NewVector2(x+r+float32(i)*(2*r+r), cy)
		material.DrawSugarBall(p.X, p.Y, r, look.Right, i < done)
	}
	return run.RightPerLevel*3*r - r
}

// reviewSize is the most cards one gjentaking session takes.
const reviewSize = 15

// sessionSize is how many questions this lesson or session has.
func (g *Game) sessionSize() int {
	if g.mode == modeReview {
		return g.reviewTotal
	}
	return g.lesson.Questions
}

// The phone shows a lesson's progress and free practice's tally on chips
// in its header (rank_touch.go); a lesson's questions are counted with
// the lesson list's glyph, a stack of cards (menus.DrawCardStack).

// Free practice has no end to count down to: its chip tallies instead, a
// green ball and the answers right, a red one and the answers wrong.

// tallyWidth is how wide the tally is, with balls of radius r and digits
// of the given size.
func (g *Game) tallyWidth(r, size float32) float32 {
	right, wrong := fmt.Sprint(g.right), fmt.Sprint(g.total-g.right)
	return 2*(2*r+10) + g.WidthIn(g.DigitFont, right, size) + 22 +
		g.WidthIn(g.DigitFont, wrong, size)
}

// drawTally draws the tally from x, its middle at cy.
func (g *Game) drawTally(x, cy, r, size float32) {
	ts := look.TextScale()
	for _, t := range []struct {
		n int
		c rl.Color
	}{{g.right, look.Right}, {g.total - g.right, look.Wrong}} {
		s := fmt.Sprint(t.n)
		material.DrawSugarBall(x+r, cy, r, t.c, true)
		g.Digits(s, x+2*r+10, cy-size*ts/2, size, look.Ink)
		x += 2*r + 10 + g.WidthIn(g.DigitFont, s, size) + 22
	}
}
