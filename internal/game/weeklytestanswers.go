package game

import (
	"fmt"

	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/material"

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
	title := fmt.Sprintf(g.Tr("Vekeprøve: %d av %d rette"),
		g.right, g.total)
	if look.Touch {
		g.drawMenuHeader(title, "", true)
	} else {
		g.Title(title, look.Margin,
			macTitleY(g.TitleFont, macMenuTitle), macMenuTitle,
			look.Ink)
		g.drawEscUnder(look.Margin, macMenuEscY(g.TitleFont))
	}
	ts := look.TextScale()
	for i, b := range g.weeklyTestAnswerRows() {
		r := b.Rect
		fill := look.ButtonFill
		if i == t.lit || control.Hovered(b) {
			fill = look.HoverFill
		}
		look.DrawShape(r, look.Corners{look.Small, look.Small,
			look.Small, look.Small}, fill)
		ball := look.Right
		if !t.right[i] {
			ball = look.Wrong
		}
		rad := min(11*ts, r.Height/4)
		material.DrawSugarBall(r.X+18+rad, r.Y+r.Height/2, rad, ball,
			true)
		size := min(24, r.Height/ts*0.45)
		y := r.Y + (r.Height-size*ts)/2
		x := r.X + 18 + 2*rad + 16
		names := drill.Shapes[drill.KindInterval]
		g.Text(names[t.shapes[i]].Name, x, y, size, look.Ink)
		if !t.right[i] {
			// what was answered
			yours := "du svara: " + names[t.chosen[i]].Name
			g.Text(yours, r.X+r.Width/2, y, size, look.Wrong)
		}
	}
}

func (g *Game) updateWeeklyTestAnswers() {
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
