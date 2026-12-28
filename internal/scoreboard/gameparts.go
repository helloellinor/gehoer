package scoreboard

import (
	"fmt"
	"math"
	"strconv"

	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/praise"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The parts of the board that ends Spel, from the top: the score, the
// record, the level with its balls, the run's two numbers, and the rank.

// lit is a fill made as much lighter as a puffy face is drawn darker, so the
// panel keeps the paper's warmth.
func lit(c rl.Color) rl.Color {
	return look.Shade(c, 1/(1-material.RestDarken))
}

// drawLevel draws «Nivå 6», the six balls and the number of the level
// they lead to, w wide from x, their middle at cy.
func (b *Board) drawLevel(x, cy, w float32) {
	g := &b.Result.Game
	name := b.Tr(fmt.Sprintf("Nivå %d", g.Level))
	next := strconv.Itoa(g.Level + 1)
	top := cy - lineH(levelSize)/2
	b.TextIn(b.ButtonFont, name, x, top, levelSize, look.Ink)
	left := b.WidthIn(b.ButtonFont, name, levelSize)
	size := levelSize * 1.15
	right := b.WidthIn(b.DigitFont, next, size)
	b.Digits(next, x+w-right, cy-lineH(size)/2, size, look.Ink)
	// the balls fill the room between, as far apart as in play
	const air = 28
	room := w - left - right - 2*air
	const n = run.PipsPerLevel
	r := min(room/(3*n-1), lineH(levelSize)*0.6)
	from := x + left + air + (room-(3*n-1)*r)/2
	for i := range n {
		material.DrawSugarBall(from+r+float32(i)*3*r, cy, r, look.Right,
			i < g.Pips)
	}
}

// drawScore draws the score counting up, its middle at x and its ink's top
// at y; smaller when it is wider than w.
func (b *Board) drawScore(x, y, size, w float32, now float64) {
	rn := &b.Result.Run
	since := now - b.at
	t := min(1, since/0.9)
	shown := strconv.Itoa(int(float64(rn.Score)*
		(1-math.Pow(1-t, 3)) + 0.5))
	full := rl.MeasureTextEx(b.BigFont, strconv.Itoa(rn.Score), size, 0).X
	size *= min(1, w/full)
	if rn.Record && t >= 1 {
		size *= effects.Swell(since-0.9, 0.12)
	}
	x -= rl.MeasureTextEx(b.BigFont, shown, size, 0).X / 2
	write := func(x, y float32, c rl.Color) {
		rl.DrawTextEx(b.BigFont, shown, rl.NewVector2(x, y), size, 0, c)
	}
	y -= size * digitAbove
	if rn.Record {
		effects.Edged(x, y, effects.DotOutlineOf(size), look.Star, write)
		return
	}
	write(x, y, look.Ink)
}

// drawRecord draws the line under the score: a new record, how near it was,
// or the record. It is no wider than w.
func (b *Board) drawRecord(x, y, w float32, now float64) {
	rn := &b.Result.Run
	if rn.Record {
		const word = "Ny rekord!"
		sw := effects.Swell(now-b.at-0.6, 0.2)
		// the French is long
		sw *= min(1, w/b.WidthIn(b.TitleFont, word, recordSize))
		x -= b.WidthIn(b.TitleFont, word, recordSize*sw) / 2
		effects.Edged(x, y, effects.OutlineOf(lineH(recordSize)*sw),
			look.Star, func(x, y float32, c rl.Color) {
				b.Title(word, x, y, recordSize*sw, c)
			})
		return
	}
	if rn.Best <= 0 {
		return
	}
	line := b.Tr(fmt.Sprintf("rekord %d", rn.Best))
	b.Text(line, x-b.TextWidth(line, recordSize)/2, y, recordSize, look.Muted)
}

// stats are the run's two numbers beside the level.
func (b *Board) stats() [2]stat {
	return [2]stat{
		{strconv.Itoa(b.Result.Game.Right), "rette"},
		{strconv.Itoa(b.Result.BestCombo), "lengste kombo"},
	}
}

// drawStat draws a number and its name after it, and gives the width.
func (b *Board) drawStat(s stat, x, y float32) float32 {
	b.TextIn(b.ButtonFont, s.n, x, y, statSize, look.Ink)
	n := b.WidthIn(b.ButtonFont, s.n, statSize) + 10
	small := statSize * 0.8
	drop := (lineH(statSize) - lineH(small)) * 0.75
	b.Text(s.name, x+n, y+drop, small, look.Muted)
	return n + b.TextWidth(b.Tr(s.name), small)
}

// drawStats draws the two at the edges of a line w wide.
func (b *Board) drawStats(x, y, w float32) {
	s := b.stats()
	b.drawStat(s[0], x, y)
	small := statSize * 0.8
	right := b.WidthIn(b.ButtonFont, s[1].n, statSize) + 10 +
		b.TextWidth(b.Tr(s[1].name), small)
	b.drawStat(s[1], x+w-right, y)
}

// newsMost is how many new intervals are named; more are counted.
const newsMost = 2

// newsLine is what the run brought: «Nytt: Liten sekund».
func (b *Board) newsLine() string {
	fresh := b.Result.Game.Fresh
	if len(fresh) == 0 {
		return ""
	}
	line := b.Tr("Nytt: " + drill.Shapes[drill.KindInterval][fresh[0]].Name)
	for _, s := range fresh[1:min(len(fresh), newsMost)] {
		line += ", " + b.Tr(drill.Shapes[drill.KindInterval][s].Name)
	}
	if more := len(fresh) - newsMost; more > 0 {
		line += fmt.Sprintf(" +%d", more)
	}
	return line
}

// drawNews draws what the run brought from (x, y), under the level that
// brought it; smaller when it is wider than w.
func (b *Board) drawNews(x, y, w float32) {
	line := b.newsLine()
	if line == "" {
		return
	}
	size := newsSize * min(1, w/b.WidthIn(b.ButtonFont, line, newsSize))
	b.TextIn(b.ButtonFont, line, x, y, size, look.Ink)
}

// drawRankBar draws the rank, its points and its bar w wide from (x, y):
// flat for the points from before, candy for those of this run, and an
// empty groove for what is left.
func (b *Board) drawRankBar(x, y, w float32, now float64) {
	xp := b.xp(now)
	b.DrawRankLine(xp, x, y, w, rankSize, look.Ink)
	y += lineH(rankSize) + 10
	round := look.Corners{barH / 2, barH / 2, barH / 2, barH / 2}
	groove := rl.NewRectangle(x, y, w, barH)
	look.DrawShape(groove, round, look.Shade(look.ButtonFill, 0.86))
	rank, _, _ := praise.RankOf(xp)
	was, into, cost := praise.RankOf(b.Result.XPStart)
	before := float32(0)
	if was == rank {
		before = w * float32(into) / float32(cost)
	}
	end := max(barH, w*praise.RankShare(xp))
	if before > barH {
		look.DrawShape(rl.NewRectangle(x, y, min(end, before+barH), barH),
			round, look.Mix(look.ButtonFill, look.Star, 0.55))
	}
	if end > before {
		from := min(before, end-barH)
		material.DrawSugarBar(rl.NewRectangle(x+from, y-2, end-from,
			barH+4), look.Star)
	}
}
