package game

import (
	"fmt"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/menus"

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
	// the rows of the lesson list, as high and as far apart; in as
	// many columns as it takes to fit them, the columns sharing the
	// width and the rows shared evenly among them (6 and 6, not 9
	// and 3)
	h, gap := float32(menus.MacRowH),
		float32(menus.MacRowStep-menus.MacRowH)
	if look.Touch {
		h, gap = menus.RowH, look.Pad
	}
	perCol := max(1, int((area.Height+gap)/(h+gap)))
	cols := (n + perCol - 1) / perCol
	perCol = (n + cols - 1) / cols
	w := (area.Width - float32(cols-1)*gap) / float32(cols)
	rows := make([]control.Button, n)
	for i := range rows {
		c, k := float32(i/perCol), float32(i%perCol)
		rows[i] = control.Button{Rect: rl.NewRectangle(
			area.X+c*(w+gap), area.Y+k*(h+gap), w, h)}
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
	g.Voice.Hush()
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
		g.drawMenuHeader("Vekeprøve")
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
	// a row a question, drawn as a row of the lesson list: its ball,
	// green or red, the interval asked, and a missed one's answer red
	// against the right edge, where a lesson's score stands
	names := drill.Shapes[drill.KindInterval]
	const size = 20
	capMid := g.CapOffsetIn(g.TextFont, size) +
		g.CapHeight(g.TextFont, size)/2
	for i, b := range rows {
		fill := look.ButtonFill
		over := control.Hovered(b)
		if over || i == t.lit {
			fill = look.HoverFill
		}
		down := over && control.Held(b)
		material.DrawPuffy(b.Rect, menus.RowCorners(b.Rect), fill,
			down)
		if down {
			b.Rect.Y += material.Sink // what stands on it goes down
		}
		row := b.Rect
		cy := row.Y + row.Height/2
		ball := look.Right
		if !t.right[i] {
			ball = look.Wrong
		}
		br := g.CapHeight(g.TextFont, size) * 0.6
		material.DrawSugarBall(row.X+18+br, cy, br, ball, true)
		g.Text(names[t.shapes[i]].Name, row.X+18+2*br+12, cy-capMid,
			size, look.Ink)
		if !t.right[i] {
			yours := names[t.chosen[i]].Name
			x := row.X + row.Width - 18 - g.TextWidth(yours, size)
			g.Text(yours, x, cy-capMid, size, look.Wrong)
		}
	}
}

func (g *Game) updateWeeklyTestAnswers() {
	g.soundSchedule() // a row's tones, as they come
	if g.backPressed() {
		g.Voice.Hush()
		g.Player.Stop()
		g.schedule = g.schedule[:0]
		g.compare = nil
		g.Screen = commons.ScreenReviewDone // back to the board
		return
	}
	for i, b := range g.weeklyTestAnswerRows() {
		if control.Pressed(b) {
			g.weeklyTest.lit = i
			g.playWeeklyTestAnswer(i)
		}
	}
}

// PreviewWeeklyTestBoard takes a Vekeprøve on every interval, three
// of them missed, and shows its board (cmd/preview).
func (g *Game) PreviewWeeklyTestBoard() {
	for s := drill.Min2; s <= drill.Octave; s++ {
		g.Cards.Introduce(drill.Card{Kind: drill.KindInterval, Shape: s})
	}
	g.Progress.WeeklyTests = nil // due, whatever was taken before
	g.startReview()
	for i := 0; g.weeklyTest.running; i++ {
		g.unlockAt = 0
		c := g.q.choice
		if i%4 == 1 { // a miss, now and then
			c = (c + 1) % len(g.lesson.Choices)
		}
		g.answer(c)
	}
	g.board.at -= 3
}

// PreviewWeeklyTestAnswers shows that test's answers, «Sjå svara».
func (g *Game) PreviewWeeklyTestAnswers() {
	g.PreviewWeeklyTestBoard()
	g.weeklyTest.lit = -1
	g.Screen = commons.ScreenWeeklyTestAnswers
}
