package scoreboard

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/kit"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/praise"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The parts of the board that ends Spel, from the top: the score, the
// record, the level with its balls, what is new, the run's two numbers, and
// the rank.

// lit is a fill made as much lighter as a puffy face is drawn darker, so the
// panel keeps the paper's warmth.
func lit(c rl.Color) rl.Color {
	return look.Shade(c, 1/(1-material.RestDarken))
}

// drawLevel draws «Nivå 6», the six balls and the number of the level
// they lead to, w wide from x, their middle at cy. The two numbers are
// alike, in the reading font: the player cannot set them, and the dot font
// is for a number that can be set.
func (b *Board) drawLevel(x, cy, w float32) {
	g := &b.Result.Game
	name := b.Tr(fmt.Sprintf("Nivå %d", g.Level))
	next := strconv.Itoa(g.Level + 1)
	top := cy - lineH(levelSize)/2
	b.TextIn(b.ButtonFont, name, x, top, levelSize, look.Ink)
	left := b.WidthIn(b.ButtonFont, name, levelSize)
	right := b.WidthIn(b.ButtonFont, next, levelSize)
	b.TextIn(b.ButtonFont, next, x+w-right, top, levelSize, look.Ink)
	// room for two digits at each end, so the balls stand still from
	// level 1 to 98
	digit := b.WidthIn(b.ButtonFont, "0", levelSize)
	if g.Level < 10 {
		left += digit
	}
	right = max(right, 2*digit)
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

// scoreWide is how wide the score is at size: a cell for each digit it ends
// with, so nothing moves while it counts up.
func (b *Board) scoreWide(size float32) float32 {
	return float32(kit.Cells(b.Result.Run.Score)) *
		kit.CellWidth(b.BigFont, size)
}

// drawCount draws the score counting up from nothing, quickly, its cells
// ending at right and its line's top at y.
func (b *Board) drawCount(right, y, size float32, now float64) {
	rn := &b.Result.Run
	t := min(1, (now-b.at)/0.9)
	shown := strconv.Itoa(int(float64(rn.Score)*
		(1-math.Pow(1-t, 3)) + 0.5))
	write := func(right, y float32, c rl.Color) {
		kit.WriteCells(b.BigFont, shown, right, y, size, c)
	}
	if rn.Record {
		effects.Edged(right, y, effects.DotOutlineOf(size), look.Star,
			write)
		return
	}
	write(right, y, look.Ink)
}

// drawScore draws the score with its middle at x and its ink's top at y;
// smaller when it is wider than w.
func (b *Board) drawScore(x, y, size, w float32, now float64) {
	size *= min(1, w/b.scoreWide(size))
	b.drawCount(x+b.scoreWide(size)/2, y-size*digitAbove, size, now)
}

// drawRecord draws the line under the score: a new record, how near it was,
// or the record. It is no wider than w.
func (b *Board) drawRecord(x, y, w float32) {
	rn := &b.Result.Run
	if rn.Record {
		const word = "Ny rekord!"
		// the French is long
		fit := min(1, w/b.WidthIn(b.TitleFont, word, recordSize))
		x -= b.WidthIn(b.TitleFont, word, recordSize*fit) / 2
		effects.Edged(x, y, effects.OutlineOf(lineH(recordSize)*fit),
			look.Star, func(x, y float32, c rl.Color) {
				b.Title(word, x, y, recordSize*fit, c)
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

// newsLine names what the run brought: «Vesle sekst, stor septim».
func (b *Board) newsLine() string {
	fresh := b.Result.Game.Fresh
	if len(fresh) == 0 {
		return ""
	}
	first := drill.Shapes[drill.KindInterval][fresh[0]].Name
	line := localization.Capital(b.Tr(first))
	for _, s := range fresh[1:min(len(fresh), newsMost)] {
		line += ", " + b.Tr(drill.Shapes[drill.KindInterval][s].Name)
	}
	if more := len(fresh) - newsMost; more > 0 {
		line += fmt.Sprintf(" +%d", more)
	}
	return line
}

// newsWord is what stands beside the names: «nytt», the voice's word for a
// new interval without its colon.
func (b *Board) newsWord() string {
	return strings.ToLower(strings.TrimRight(b.Tr("Nytt: "),
		": "+string(localization.ThinSpace)))
}

// drawNews draws what the run brought on a line w wide from (x, y), as the
// numbers under it: the names in ink, and small at the other end what they
// are. The names are smaller when there is no room for them.
func (b *Board) drawNews(x, y, w float32) {
	line := b.newsLine()
	if line == "" {
		return
	}
	small, word := statSize*0.8, b.newsWord()
	drop := (lineH(statSize) - lineH(small)) * 0.75
	wordW := b.TextWidth(word, small)
	b.Text(word, x+w-wordW, y+drop, small, look.Muted)
	size := statSize * min(1, (w-wordW-20)/
		b.WidthIn(b.ButtonFont, line, statSize))
	b.TextIn(b.ButtonFont, line, x, y+(lineH(statSize)-lineH(size))*0.75,
		size, look.Ink)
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
