package scoreboard

import (
	"fmt"

	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/layout"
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

// Test is a Vekeprøve that has been taken. Which answers were right is
// in Result.Answers.
type Test struct {
	// Asked and Chosen are, for each question, the interval asked and
	// the one answered (numbers in drill.Shapes).
	Asked, Chosen []int
	// Last is the Vekeprøve before this one, if HadLast.
	Last    drill.WeeklyTest
	HadLast bool
}

// AnswerRows are the rows of the answers page, one a question, as
// buttons to tap.
func (b *Board) AnswerRows() []control.Button {
	area := b.PageRoom()
	if !look.Touch {
		area = layout.MacRoom(b.Canvas(), 20)
	}
	if b.Result.Test == nil || len(b.Result.Test.Chosen) == 0 {
		return nil
	}
	n := len(b.Result.Test.Chosen)
	// over the rows, the score: its balls and its digits
	top := 64 * look.TextScale()
	area.Y += top
	area.Height -= top
	// the rows of the lesson list, as high and as far apart
	h, gap := float32(menus.MacRowH),
		float32(menus.MacRowStep-menus.MacRowH)
	if look.Touch {
		h, gap = menus.RowH, look.Pad
	}
	rows := make([]control.Button, n)
	for i, r := range layout.LayRows(area, n, h, gap) {
		rows[i].Rect = r
	}
	return rows
}

// BallButtons are the balls of a Vekeprøve's board, as buttons: a little
// larger than the board draws them, so a finger finds them.
func (b *Board) BallButtons() []control.Button {
	if b.Result.Test == nil {
		return nil
	}
	const r = ballR
	x := b.answersLeft()
	y := b.Layout().BallsY + r
	out := make([]control.Button, len(b.Result.Test.Chosen))
	for i := range out {
		cx := x + r + float32(i)*3*r
		out[i] = control.Button{Rect: rl.NewRectangle(cx-1.5*r,
			y-2*r, 3*r, 4*r)}
	}
	return out
}

// UpdateAnswers lights the row pressed on the answers page and gives its
// question, to be played; -1 when none was pressed.
func (b *Board) UpdateAnswers() int {
	pressed := -1
	for i, row := range b.AnswerRows() {
		if control.Pressed(row) {
			b.Lit, pressed = i, i
		}
	}
	return pressed
}

// DrawAnswers draws the answers page.
func (b *Board) DrawAnswers() {
	// the house style: a short title, and the rest drawn
	b.DrawPageHeader("Vekeprøve")
	rows := b.AnswerRows()
	if len(rows) == 0 {
		return
	}
	res := &b.Result
	ts := look.TextScale()
	// the score: a ball an answer, green or red, and its digits
	x, cy := rows[0].Rect.X, rows[0].Rect.Y-32*ts
	w := b.drawAnswerBalls(x, cy)
	score := fmt.Sprintf("%d/%d", res.Right, res.Total)
	b.Digits(score, x+w+24, cy-15*ts, 30, look.Ink)
	for i, row := range rows {
		b.drawAnswer(i, row)
	}
}

// drawAnswer draws question i as a row of the lesson list: its ball,
// green or red, the interval asked, and a missed one's answer red
// against the right edge, where a lesson's score stands.
func (b *Board) drawAnswer(i int, button control.Button) {
	const size = 20
	names := drill.Shapes[drill.KindInterval]
	test, right := b.Result.Test, b.Result.Answers[i]
	capH := b.CapHeight(b.TextFont, size)
	capMid := b.CapOffsetIn(b.TextFont, size) + capH/2

	fill := look.ButtonFill
	over := control.Hovered(button)
	if over || i == b.Lit {
		fill = look.HoverFill
	}
	down := over && control.Held(button)
	row := button.Rect
	material.DrawPuffy(row, menus.RowCorners(row), fill, down)
	if down {
		row.Y += material.Sink // what stands on it goes down
	}
	cy := row.Y + row.Height/2
	ball := look.Right
	if !right {
		ball = look.Wrong
	}
	br := capH * 0.6
	material.DrawSugarBall(row.X+18+br, cy, br, ball, true)
	b.Text(names[test.Asked[i]].Name, row.X+18+2*br+12, cy-capMid, size,
		look.Ink)
	if !right {
		yours := names[test.Chosen[i]].Name
		x := row.X + row.Width - 18 - b.TextWidth(yours, size)
		b.Text(yours, x, cy-capMid, size, look.Wrong)
	}
}
