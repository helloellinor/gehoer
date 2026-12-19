package game

import (
	"fmt"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Every point ever won counts towards a rank, in every part of the program.
// The ranks come quickly at first and slower later, so there is always one
// in sight.

var rankNames = []string{
	"Nybyrjar", "Lærling", "Spelemann", "Musikant", "Kantor",
	"Organist", "Kapellmeister", "Maestro", "Virtuos", "Meister",
}

// rankCost is the points from rank r to the next.
func rankCost(r int) int { return 1000 + 500*r }

// rankOf gives the rank of a total, the points into it, and what the next costs.
func rankOf(xp int) (rank, into, cost int) {
	for {
		cost = rankCost(rank)
		if xp < cost {
			return rank, xp, cost
		}
		xp -= cost
		rank++
	}
}

func rankName(rank int) string {
	if rank < len(rankNames) {
		return rankNames[rank]
	}
	return fmt.Sprintf("%s %d", rankNames[len(rankNames)-1], rank-len(rankNames)+2)
}

// rankShare is how far the total xp has come towards the next rank.
func rankShare(xp int) float32 {
	_, into, cost := rankOf(xp)
	return float32(into) / float32(cost)
}

// drawRankLine draws the rank's name, and on the right the points towards
// the next; the bar is the bottom edge of the container it stands in.
func (g *core) drawRankLine(xp int, x, y, width, size float32, ink rl.Color) {
	rank, into, cost := rankOf(xp)
	g.TextIn(g.ButtonFont, rankName(rank), x, y, size, ink)
	if width <= 0 {
		return // the name only
	}
	next := fmt.Sprintf("%d / %d", into, cost)
	g.TextRight(next, x+width, y+(size-18)*look.TextScale()/2, 18, look.Muted)
}

// drawCollection draws the twelve intervals as dots: lit for those the game
// has brought so far, and beating for those that came in this run.
func (g *core) drawCollection(cx, cy, r float32, fresh []int, now float64) {
	have := map[int]bool{}
	if g.progress.BestLevel > 0 {
		for _, s := range blitzChoices(g.progress.BestLevel - 1) {
			have[s] = true
		}
	}
	isNew := map[int]bool{}
	for _, s := range fresh {
		isNew[s] = true
	}
	gap := r * 1.2
	x := cx - (12*2*r+11*gap)/2 + r
	for s := 0; s < 12; s++ {
		p := rl.NewVector2(x+float32(s)*(2*r+gap), cy)
		switch {
		case isNew[s]:
			k := 1 + 0.25*float32(math.Abs(math.Sin(now*5)))
			material.DrawSugarBall(p.X, p.Y, r*k, look.Star, true)
		case have[s]:
			material.DrawSugarBall(p.X, p.Y, r, look.Right, true)
		default:
			material.DrawSugarBall(p.X, p.Y, r, look.Faint, false)
		}
	}
}

// drawLevelPips shows the right answers of this level as dots from (x, cy).
// drawQuestionPips shows a lesson's questions as balls from (x, cy): green
// for a right answer, red for a wrong one, a blue ring for the one being
// asked and grey rings for those still to come. It returns the width.
func (g *Game) drawQuestionPips(x, cy, r float32) float32 {
	n := g.sessionSize()
	for i := 0; i < n; i++ {
		px := x + r + float32(i)*3*r
		switch {
		case i < len(g.results) && g.results[i]:
			material.DrawSugarBall(px, cy, r, look.Right, true)
		case i < len(g.results):
			material.DrawSugarBall(px, cy, r, look.Wrong, true)
		case i == len(g.results):
			material.DrawSugarBall(px, cy, r, look.Blue, false)
		default:
			material.DrawSugarBall(px, cy, r, look.Faint, false)
		}
	}
	return float32(n)*3*r - r
}

func (g *Game) drawLevelPips(x, cy, r float32) float32 {
	done := g.blitz.levelRights
	for i := 0; i < rightPerLevel; i++ {
		p := rl.NewVector2(x+r+float32(i)*(2*r+r), cy)
		material.DrawSugarBall(p.X, p.Y, r, look.Right, i < done)
	}
	return rightPerLevel*3*r - r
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
// in its header (rank_touch.go).

// drawCardStack draws the glyph for questions: two cards, one behind the
// other, the front one's top left corner at (x, y), each cw by ch; k scales
// the step between them and their corners.
func drawCardStack(x, y, cw, ch, k float32) {
	look.DrawShape(rl.NewRectangle(x+5*k, y-3*k, cw, ch), look.Corners{3 * k, 3 * k, 3 * k, 3 * k}, look.Faint)
	material.DrawPuffy(rl.NewRectangle(x, y, cw, ch), look.Corners{3 * k, 3 * k, 3 * k, 3 * k}, look.Blue, false)
}

// Free practice has no end to count down to: its chip tallies instead, a
// green ball and the answers right, a red one and the answers wrong.

// tallyWidth is how wide the tally is, with balls of radius r and digits
// of the given size.
func (g *Game) tallyWidth(r, size float32) float32 {
	right, wrong := fmt.Sprint(g.right), fmt.Sprint(g.total-g.right)
	return 2*(2*r+10) + g.WidthIn(g.DigitFont, right, size) + 22 + g.WidthIn(g.DigitFont, wrong, size)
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
