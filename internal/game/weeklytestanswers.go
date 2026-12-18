package game

import (
	"fmt"

	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The answers of a Vekeprøve, after it: every interval asked, right or
// wrong, and what was answered. A tap on a row plays it: a right one
// as it was asked, a wrong one as «Høyr skilnaden» does, the right
// interval and then the one answered. Asked for by the user
// (2026-12-18): «I got an 80 on the weekly test, but I don't know what
// I got right or wrong.» The board opens it with «Sjå svara», or with
// that question lit by a tap on its ball.

// weeklyTestAnswerRows are the rows of the answers page, one a
// question, as buttons to tap.
func (g *Game) weeklyTestAnswerRows() []control.Button {
	area := menuArea()
	if !look.Touch {
		area = rl.NewRectangle(look.Margin, macRowTop,
			look.ScreenWidth-2*look.Margin,
			look.ScreenHeight-20-macRowTop)
	}
	n := len(g.weeklyTest.chosen)
	if n == 0 {
		return nil
	}
	// over the rows, the score: its balls and its digits
	top := 64 * look.TextScale()
	area.Y += top
	area.Height -= top
	gap := float32(8)
	h := min(64*look.TextScale(),
		(area.Height-gap*float32(n-1))/float32(n))
	rows := make([]control.Button, n)
	for i := range rows {
		y := area.Y + float32(i)*(h+gap)
		rows[i] = control.Button{
			Rect: rl.NewRectangle(area.X, y, area.Width, h)}
	}
	return rows
}

// weeklyTestPipButtons are the balls of the board, as buttons: where
// the board drew them last (pipsAt), a little larger than drawn, so a
// finger finds them.
func (g *Game) weeklyTestPipButtons() []control.Button {
	const r = 11 // as drawReviewBoard draws them
	at := g.weeklyTest.pipsAt
	out := make([]control.Button, len(g.weeklyTest.chosen))
	for i := range out {
		cx := at.X + r + float32(i)*3*r
		out[i] = control.Button{Rect: rl.NewRectangle(cx-1.5*r,
			at.Y-2*r, 3*r, 4*r)}
	}
	return out
}

// playWeeklyTestAnswer plays question i of the test again: asked anew
// on a root of its own, and answered as it was.
func (g *Game) playWeeklyTestAnswer(i int) {
	t := &g.weeklyTest
	index := func(shape int) int {
		for j, s := range g.lesson.Choices {
			if s == shape {
				return j
			}
		}
		return 0
	}
	g.hush()
	g.askOn(index(t.shapes[i]), -1)
	g.answered, g.chosen = true, index(t.chosen[i])
	if !t.right[i] {
		g.startCompare() // right, yours, right, named as they sound
	}
}

func (g *Game) drawWeeklyTestAnswers() {
	t := g.weeklyTest
	// the house style: a short title, and the rest drawn
	if look.Touch {
		g.drawMenuHeader("Vekeprøve", "", true)
	} else {
		g.Title("Vekeprøve", look.Margin,
			macTitleY(g.TitleFont, macMenuTitle), macMenuTitle,
			look.Ink)
		g.drawEscUnder(look.Margin, macMenuEscY(g.TitleFont))
	}
	rows := g.weeklyTestAnswerRows()
	if len(rows) == 0 {
		return
	}
	ts := look.TextScale()
	// the score: a ball an answer, green or red, and its digits
	const r = 11
	x, cy := rows[0].Rect.X, rows[0].Rect.Y-32*ts
	w := g.drawQuestionPips(x, cy, r)
	score := fmt.Sprintf("%d/%d", g.right, g.total)
	g.Digits(score, x+w+24, cy-15*ts, 30, look.Ink)
	// a row a question: the interval asked, green, as its button is
	// after an answer; a missed one with the answer red beside it
	names := drill.Shapes[drill.KindInterval]
	for i, b := range rows {
		row := b.Rect
		if i == t.lit || control.Hovered(b) {
			look.DrawShape(row, look.Corners{look.Small, look.Small,
				look.Small, look.Small}, look.HoverFill)
		}
		cw := min(340*ts, (row.Width-3*12)/2)
		chip := control.Button{Rect: rl.NewRectangle(row.X+12,
			row.Y+4, cw, row.Height-8),
			Label: names[t.shapes[i]].Name}
		control.Draw(g, chip, look.Right, look.White, false)
		if !t.right[i] {
			chip.Rect.X += cw + 12
			chip.Label = names[t.chosen[i]].Name
			control.Draw(g, chip, look.Wrong, look.White, false)
		}
	}
}

func (g *Game) updateWeeklyTestAnswers() {
	g.soundSchedule() // a row's tones, as they come
	if g.backPressed() {
		g.hush()
		g.Player.Stop()
		g.schedule = g.schedule[:0]
		g.compare = nil
		g.screen = screenReviewDone // back to the board
		return
	}
	for i, b := range g.weeklyTestAnswerRows() {
		if control.Pressed(b) {
			g.weeklyTest.lit = i
			g.playWeeklyTestAnswer(i)
		}
	}
}
