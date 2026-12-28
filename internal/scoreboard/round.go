package scoreboard

import (
	"fmt"
	"math"
	"strconv"

	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/praise"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Three proposals for the board that ends Spel, to choose among by pictures
// (PREVIEW_DESIGN in cmd/preview). The game shows the board it had until
// one is chosen; then the others go.

// Design is which board ends Spel.
type Design int

const (
	// DesignNow is the board as players have it.
	DesignNow Design = iota
	// DesignRow has the level and its six balls in a row, as in play.
	DesignRow
	// DesignLadder has a column for each level, the last one of balls.
	DesignLadder
	// DesignDial has the level in a ring of its six balls.
	DesignDial
)

// Shown is the board that ends Spel.
var Shown = DesignNow

// The sizes of the proposals.
const (
	roundW   = 640 // what is in the panel, at the widest
	roundPad = 32  // from the panel's edge in to it
	barH     = 16  // the rank's bar
)

// roundLayout is where a proposal's parts stand.
type roundLayout struct {
	panel       rl.Rectangle
	x, w        float32 // what is in the panel: its left edge, its width
	gap         float32 // between the parts
	again, home control.Button
}

// layRound lays out a panel that holds parts so high in all, over buttons
// as wide as itself: one group, its middle at the screen's or, upright, the
// main button within the thumb's reach.
func (b *Board) layRound(height, gap float32) roundLayout {
	upright := look.Touch && look.Portrait()
	l := roundLayout{gap: gap}
	l.w = min(look.ScreenWidth-2*look.Pad-2*roundPad, roundW)
	l.again, l.home = EndButtons()
	w, h := l.w+2*roundPad, l.again.Rect.Height
	left := (look.ScreenWidth - w) / 2
	under := h
	if upright {
		under = h + 16 + h*0.7
	}
	height += 2 * roundPad
	top := (look.ScreenHeight - height - look.Pad - under) / 2
	if upright {
		// not over the top of a low screen
		top = max(look.Pad, look.ScreenHeight*0.66-look.Pad-height)
	}
	l.panel = rl.NewRectangle(left, top, w, height)
	l.x = left + roundPad
	y := top + height + look.Pad
	if upright {
		l.again.Rect = rl.NewRectangle(left, y, w, h)
		l.home.Rect = rl.NewRectangle(left, y+h+16, w, h*0.7)
		return l
	}
	// lying there is less height: the two beside each other
	third := (w - 16) / 3
	l.home.Rect = rl.NewRectangle(left, y, third, h)
	l.again.Rect = rl.NewRectangle(left+third+16, y, w-third-16, h)
	return l
}

// drawRound draws the proposal shown.
func (b *Board) drawRound(now float64) {
	switch Shown {
	case DesignRow:
		b.drawRowBoard(now)
	case DesignLadder:
		b.drawLadderBoard(now)
	case DesignDial:
		b.drawDialBoard(now)
	}
}

// lit is a fill made as much lighter as a puffy face is drawn darker, so the
// panel keeps the paper's warmth.
func lit(c rl.Color) rl.Color {
	return look.Shade(c, 1/(1-material.RestDarken))
}

// roundGap is the room between the parts of a proposal.
func roundGap() float32 {
	if look.Touch && !look.Portrait() {
		return 20
	}
	return 32
}

// roundScore is the text size of the score.
func roundScore() float32 {
	if look.Touch && !look.Portrait() {
		return ScoreSize
	}
	return ScoreSize * 1.3
}

// The heights of the parts, the text's own scale counted.
func lineH(size float32) float32 { return size * look.TextScale() }

func rankH() float32 { return lineH(rankSize) + 10 + barH }

const (
	scoreInk = 0.72 // the digits' share of their text size
)

// The text sizes: on a phone, and on the Mac, where text is not scaled.
var (
	recordSize = sized(20, 22)
	levelSize  = sized(28, 34)
	statSize   = sized(24, 26)
	newsSize   = sized(20, 22)
	rankSize   = sized(22, 24)
)

func sized(phone, mac float32) float32 {
	if look.Touch {
		return phone
	}
	return mac
}

// ---- A: the level and its balls in a row ----

func (b *Board) drawRowBoard(now float64) {
	size, gap := roundScore(), roundGap()
	news := b.newsH()
	const rowPad = 18
	rowH := lineH(levelSize) + 2*rowPad
	height := size*scoreInk + 8 + lineH(recordSize) + gap + rowH + news +
		gap + lineH(statSize) + gap + rankH()
	l := b.layRound(height, gap)
	material.DrawPuffy(l.panel, panelCorners, lit(look.ButtonFill), false)
	mid := l.panel.X + l.panel.Width/2
	y := l.panel.Y + roundPad

	b.drawScoreIn(mid, y, size, l.w, true, now)
	y += size*scoreInk + 8
	b.drawRecord(mid, y, l.w, true, now)
	y += lineH(recordSize) + gap

	// the level: a tray cut into the panel, the balls lying in it
	plate := rl.NewRectangle(l.x-roundPad/2, y, l.w+roundPad, rowH)
	c := look.Corners{look.Pad, look.Pad, look.Pad, look.Pad}
	material.DrawCutout(plate, c, look.Background)
	b.drawLevelRow(l.x, y+rowH/2, l.w)
	y += rowH
	b.drawNews(mid, y, l.w)
	y += news + gap

	b.drawStats(l.x, y, l.w)
	y += lineH(statSize) + gap
	b.drawRankBar(l.x, y, l.w, now)
	b.drawRoundButtons(l)
}

// drawLevelRow draws «Nivå 6», the six balls and the number of the level
// they lead to, w wide from x, their middle at cy.
func (b *Board) drawLevelRow(x, cy, w float32) {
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

// ---- B: a column for each level ----

func (b *Board) drawLadderBoard(now float64) {
	size, gap := roundScore(), roundGap()
	news := b.newsH()
	ladder := float32(168)
	if look.Touch && !look.Portrait() {
		ladder = 132
	}
	foot := lineH(rankSize) + 8
	height := size*scoreInk + 8 + lineH(recordSize) + gap + ladder + foot +
		news + gap + lineH(statSize) + gap + rankH()
	l := b.layRound(height, gap)
	material.DrawPuffy(l.panel, panelCorners, lit(look.ButtonFill), false)
	mid := l.panel.X + l.panel.Width/2
	y := l.panel.Y + roundPad

	b.drawScoreIn(mid, y, size, l.w, true, now)
	y += size*scoreInk + 8
	b.drawRecord(mid, y, l.w, true, now)
	y += lineH(recordSize) + gap
	b.drawLadder(l.x, y, l.w, ladder)
	y += ladder + foot
	b.drawNews(mid, y, l.w)
	y += news + gap
	b.drawStats(l.x, y, l.w)
	y += lineH(statSize) + gap
	b.drawRankBar(l.x, y, l.w, now)
	b.drawRoundButtons(l)
}

// drawLadder draws twelve levels as columns h high: candy for those won in
// this run, gold where it came further than ever; six balls for the one it
// ended on; flat for those only reached before; an empty rim for the rest.
func (b *Board) drawLadder(x, y, w, h float32) {
	g := &b.Result.Game
	const n = 12
	first := max(1, max(g.Level, g.Before)+2-n)
	// a ball's radius from the height, five gaps of a quarter ball between
	r := h / (2*run.PipsPerLevel + 0.4*(run.PipsPerLevel-1))
	step := (w - 2*r) / (n - 1)
	for i := range n {
		level := first + i
		cx := x + r + float32(i)*step
		col := rl.NewRectangle(cx-r, y, 2*r, h)
		round := look.Corners{r, r, r, r}
		switch {
		case level < g.Level:
			c := look.Right
			if level >= g.Before && g.Before > 0 {
				c = look.Star
			}
			material.DrawSugarBar(col, c)
		case level == g.Level:
			for p := range run.PipsPerLevel {
				cy := y + h - r - float32(p)*2.4*r
				material.DrawSugarBall(cx, cy, r, look.Right,
					p < g.Pips)
			}
			b.Label(fmt.Sprintf("Nivå %d", level), b.clampMid(cx,
				fmt.Sprintf("Nivå %d", level), rankSize, x, w), y+h+8, rankSize,
				look.Ink)
		case level < g.Before:
			look.DrawShape(col, round,
				look.Mix(look.ButtonFill, look.Right, 0.35))
		default:
			look.DrawShape(col, round, look.Shade(look.ButtonFill, 0.88))
		}
	}
}

// clampMid moves the middle of a label so that it keeps within x to x+w.
func (b *Board) clampMid(cx float32, s string, size, x, w float32) float32 {
	half := b.LabelWidth(b.Tr(s), size) / 2
	return max(x+half, min(x+w-half, cx))
}

// ---- C: the level in a ring of its balls ----

func (b *Board) drawDialBoard(now float64) {
	gap := roundGap()
	news := b.newsH()
	const dial = 236
	height := dial + news + gap + rankH()
	l := b.layRound(height, gap)
	material.DrawPuffy(l.panel, panelCorners, lit(look.ButtonFill), false)
	y := l.panel.Y + roundPad
	// its balls begin at the panel's left edge, as all else in it
	const wide = dial * dialWide
	b.drawDial(l.x+wide/2, y+dial/2, dial/2)

	// beside it, from one left edge: the score, the record, the numbers
	x := l.x + wide + 40
	w := l.x + l.w - x
	size := roundScore() * 0.92
	column := size*scoreInk + 8 + lineH(recordSize) + 16 +
		2*lineH(statSize)
	top := y + (dial-column)/2
	b.drawScoreIn(x, top, size, w, false, now)
	top += size*scoreInk + 8
	b.drawRecord(x, top, w, false, now)
	top += lineH(recordSize) + 16
	for _, s := range b.stats() {
		b.drawStat(s, x, top)
		top += lineH(statSize)
	}
	y += dial
	b.drawNews(l.x+b.newsW(l.w)/2, y, l.w)
	y += news + gap
	b.drawRankBar(l.x, y, l.w, now)
	b.drawRoundButtons(l)
}

// dialBall is a ball's radius as a share of the dial's, and dialWide how wide
// the dial is as a share of its height: no ball stands at its sides.
const (
	dialBall = 0.16
	dialWide = (1-dialBall)*0.8660254 + dialBall
)

// drawDial draws the level's number in a round tray, its word under it,
// and the level's balls round it, filled clockwise from the top.
func (b *Board) drawDial(cx, cy, radius float32) {
	g := &b.Result.Game
	const n = run.PipsPerLevel
	r := radius * dialBall
	in := radius - 2*r - 5
	plate := rl.NewRectangle(cx-in, cy-in, 2*in, 2*in)
	material.DrawCutout(plate, look.Corners{in, in, in, in},
		look.Background)
	num := strconv.Itoa(g.Level)
	size := in * 1.35
	word := sized(17, 22)
	inkH := size * scoreInk
	top := cy - (inkH+6+lineH(word))/2
	nw := rl.MeasureTextEx(b.BigFont, num, size, 0).X
	rl.DrawTextEx(b.BigFont, num, rl.NewVector2(cx-nw/2,
		top-size*digitAbove), size, 0, look.Ink)
	b.TextCentered("nivå", cx, top+inkH+6, word, look.Muted)
	for i := range n {
		a := 2 * math.Pi * float64(i) / n
		bx := cx + (radius-r)*float32(math.Sin(a))
		by := cy - (radius-r)*float32(math.Cos(a))
		material.DrawSugarBall(bx, by, r, look.Right, i < g.Pips)
	}
}

// ---- what the three share ----

// digitAbove is the empty room over the big digits, as a share of their
// text size.
const digitAbove = 0.14

// drawScoreIn draws the score counting up, its ink's top at y: centred on x,
// or from x to the right; smaller when it is wider than w.
func (b *Board) drawScoreIn(x, y, size, w float32, centred bool, now float64) {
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
	if centred {
		x -= rl.MeasureTextEx(b.BigFont, shown, size, 0).X / 2
	} else {
		x -= size * 0.05 // the digits' own room at the left
	}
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
func (b *Board) drawRecord(x, y, w float32, centred bool, now float64) {
	rn := &b.Result.Run
	if rn.Record {
		const word = "Ny rekord!"
		sw := effects.Swell(now-b.at-0.6, 0.2)
		// the French is long
		sw *= min(1, w/b.WidthIn(b.TitleFont, word, recordSize))
		if centred {
			x -= b.WidthIn(b.TitleFont, word, recordSize*sw) / 2
		}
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
	if centred {
		x -= b.TextWidth(line, recordSize) / 2
	}
	b.Text(line, x, y, recordSize, look.Muted)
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

// newsH is the room the news takes, the gap over it counted.
func (b *Board) newsH() float32 {
	if len(b.Result.Game.Fresh) == 0 {
		return 0
	}
	return 14 + lineH(newsSize)
}

// newsStar is how wide the star before the news is.
const newsStar = 22

// newsFit is the news' text size, smaller when it is wider than w.
func (b *Board) newsFit(w float32) float32 {
	full := b.WidthIn(b.ButtonFont, b.newsLine(), newsSize)
	return newsSize * min(1, (w-newsStar-12)/max(1, full))
}

// newsW is how wide the news is, the star counted.
func (b *Board) newsW(w float32) float32 {
	return newsStar + 12 +
		b.WidthIn(b.ButtonFont, b.newsLine(), b.newsFit(w))
}

// drawNews draws the news under y, set smaller when it is wider than w.
func (b *Board) drawNews(cx, y, w float32) {
	line := b.newsLine()
	if line == "" {
		return
	}
	size := b.newsFit(w)
	const r = newsStar / 2
	x := cx - b.newsW(w)/2
	cy := y + 14 + lineH(newsSize)/2
	material.DrawSugarStar(x+r, cy, r*1.12, true)
	b.TextIn(b.ButtonFont, line, x+newsStar+12, cy-lineH(size)/2, size,
		look.Ink)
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

// drawRoundButtons draws the two ways on.
func (b *Board) drawRoundButtons(l roundLayout) {
	b.drawEndButtons(l.again, l.home, true)
}
