package game

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The statistics page: what you get right and what you mix up, so practice
// can go where it is needed. Four key numbers; per interval the share
// answered right; the mix-ups as a map, played against answered, redder the
// more often; and the answers of the last fourteen days. Upright in one
// column, lying down (and on the Mac) in two.

// intervalShort are short names for the intervals, for the map's edges.
func (l *language) intervalShort(i int) string {
	nn := [...]string{"v2", "s2", "v3", "s3", "r4", "tt", "r5", "v6", "s6", "v7", "s7", "r8"}
	bm := [...]string{"l2", "s2", "l3", "s3", "r4", "tt", "r5", "l6", "s6", "l7", "s7", "r8"}
	en := [...]string{"m2", "M2", "m3", "M3", "P4", "TT",
		"P5", "m6", "M6", "m7", "M7", "P8"}
	switch l {
	case english:
		return en[i]
	case bokmal:
		return bm[i]
	}
	return nn[i]
}

func (g *statsPage) drawStats() {
	var area rl.Rectangle
	if touch {
		g.drawMenuHeader("Tal", "", true)
		area = menuArea()
	} else {
		g.title("Tal", margin, macTitleY(g.titleFont, macMenuTitle), macMenuTitle, colInk)
		g.drawEscUnder(margin, macMenuEscY(g.titleFont))
		area = rl.NewRectangle(margin, macRowTop, ScreenWidth-2*margin, ScreenHeight-20-macRowTop)
	}
	st := g.stats
	if st.answers == 0 {
		g.text("Ingen svar enno.", area.X, area.Y+10, 22, colMuted)
		return
	}
	ts := textScale()
	gap := float32(pad)

	// the key numbers, a row of tiles
	right := 0
	if st.answers > 0 {
		right = int(math.Round(float64(st.answers-st.wrong) * 100 / float64(st.answers)))
	}
	tiles := []struct{ value, label string }{
		{fmt.Sprint(st.answers), "svar"},
		{fmt.Sprintf("%d%%", right), "rette"},
		{fmt.Sprint(g.progress.StreakDays), "dagar på rad"},
		{fmt.Sprint(g.progress.Stars), "stjerner"},
	}
	tileH := 64*ts + 2*pad
	tw := (area.Width - gap*float32(len(tiles)-1)) / float32(len(tiles))
	for i, t := range tiles {
		r := rl.NewRectangle(area.X+float32(i)*(tw+gap), area.Y, tw, tileH)
		drawShape(r, corners{small, small, small, small}, colButton)
		g.digits(t.value, r.X+pad, r.Y+pad, 38, colInk)
		g.text(t.label, r.X+pad, r.Y+pad+40*ts, 16, colMuted)
	}
	top := area.Y + tileH + gap

	// the charts as a bento grid: each on a tile of its own, like the key
	// numbers; the bars and the map of the same height, and beside them,
	// half as high each, the answers by day and by month
	box := func(r rl.Rectangle) rl.Rectangle {
		drawShape(r, corners{small, small, small, small}, colButton)
		return rl.NewRectangle(r.X+pad, r.Y+pad, r.Width-2*pad, r.Height-2*pad)
	}
	if portrait() {
		// one column: the bars, the map, and under them day and month side by side
		bars := rl.NewRectangle(area.X, top, area.Width, 12*28*ts+40*ts+2*pad)
		bottom := area.Y + area.Height
		// the map as high as its square grid needs at this width; day and
		// month take what is left
		mapsY := bars.Y + bars.Height + gap
		mapsH := min(g.mixupsHeight(area.Width-2*pad)+2*pad, bottom-mapsY-gap-150*ts)
		maps := rl.NewRectangle(area.X, mapsY, area.Width, mapsH)
		counts := bottom - (maps.Y + maps.Height + gap)
		half := (area.Width - gap) / 2
		g.drawIntervalBars(box(bars))
		g.drawMixups(box(maps))
		g.drawCounts(box(rl.NewRectangle(area.X, bottom-counts, half, counts)), "Svar dei siste 14 dagane", st.days[:], "i dag")
		g.drawCounts(box(rl.NewRectangle(area.X+half+gap, bottom-counts, half, counts)), "Svar dei siste 6 månadene", st.months[:], "no")
		return
	}
	// lying down: three columns side by side, so the map keeps its size
	h := area.Y + area.Height - top
	w := area.Width - 2*gap
	// the map as wide as makes its square grid fill the height; the day and
	// month charts a fifth or so; the bars the rest
	mw := g.mixupsWidth(h-2*pad) + 2*pad
	cw := w * 0.22
	bw := w - mw - cw
	cx := area.X + bw + gap + mw + gap
	half := (h - gap) / 2
	g.drawIntervalBars(box(rl.NewRectangle(area.X, top, bw, h)))
	g.drawMixups(box(rl.NewRectangle(area.X+bw+gap, top, mw, h)))
	g.drawCounts(box(rl.NewRectangle(cx, top, cw, half)), "Svar dei siste 14 dagane", st.days[:], "i dag")
	g.drawCounts(box(rl.NewRectangle(cx, top+half+gap, cw, half)), "Svar dei siste 6 månadene", st.months[:], "no")
}

// drawIntervalBars shows per interval the share answered right: a thin
// bar on its track, the number of times asked beside it.
func (g *statsPage) drawIntervalBars(r rl.Rectangle) {
	st := g.stats
	ts := textScale()
	g.textIn(g.buttonFont, "Rette per intervall", r.X, r.Y, 18, colInk)
	y := r.Y + 30*ts
	rowH := min(40*ts, (r.Y+r.Height-y)/12) // the rows spread over the tile
	nameW := float32(0)
	for i := 0; i < 12; i++ {
		nameW = max(nameW, g.textWidth(shapes[kindInterval][i].name, 15))
	}
	valueW := g.textWidth("100%  · 999", 13)
	trackX := r.X + nameW + 14
	trackW := r.Width - nameW - 14 - valueW - 14
	for i := 0; i < 12; i++ {
		cy := y + float32(i)*rowH + rowH/2
		g.text(shapes[kindInterval][i].name, r.X, cy-15*ts/2, 15, colInk)
		track := rl.NewRectangle(trackX, cy-8, trackW, 16)
		rl.DrawRectangleRounded(track, 1, 8, colKey) // lighter than the tile it lies on
		value := "–"
		if n := st.asked[i]; n > 0 {
			f := float32(st.got[i]) / float32(n)
			if f > 0 {
				drawSugarBar(rl.NewRectangle(track.X, track.Y, track.Width*f, track.Height), colRight)
			}
			value = fmt.Sprintf("%d%%  · %d", int(math.Round(float64(f*100))), n)
		}
		g.text(value, trackX+trackW+14, cy-13*ts/2, 13, colMuted)
	}
}

// mixupsLabels are the room the map's names take: the row names on the
// left, and over the grid the title and the column names.
func (g *statsPage) mixupsLabels() (left, top float32) {
	ts := textScale()
	return g.textWidth("tt", 13) + 12, 30*ts + 16*ts
}

// mixupsWidth is how wide the map is with a grid as high as h allows.
func (g *statsPage) mixupsWidth(h float32) float32 {
	left, top := g.mixupsLabels()
	return left + (h - top - 16*textScale())
}

// mixupsHeight is how high the map is with a grid as wide as w allows.
func (g *statsPage) mixupsHeight(w float32) float32 {
	left, top := g.mixupsLabels()
	return top + (w - left) + 16*textScale()
}

// drawMixups is the map of mix-ups: a row for each interval played, a
// column for each answered; the redder a square, the larger the share of
// that interval taken for that one. The diagonal, the right answers, is left
// out.
func (g *statsPage) drawMixups(r rl.Rectangle) {
	st := g.stats
	ts := textScale()
	g.textIn(g.buttonFont, "Forvekslingar", r.X, r.Y, 18, colInk)
	labelW := g.textWidth("tt", 13) + 12
	top := r.Y + 30*ts + 16*ts // title, then the column labels
	cell := min((r.Width-labelW)/12, (r.Y+r.Height-top-16*ts)/12)
	// a grid the height holds back stands in the middle of the tile, its
	// names with it; the title stays at the left
	lx := r.X + (r.Width-labelW-cell*12)/2
	grid := rl.NewRectangle(lx+labelW, top, cell*12, cell*12)
	most := 0.0
	for a := 0; a < 12; a++ {
		for b := 0; b < 12; b++ {
			if a != b && st.asked[a] > 0 {
				most = max(most, float64(st.mixed[a][b])/float64(st.asked[a]))
			}
		}
	}
	for a := 0; a < 12; a++ {
		g.text(g.tongue.intervalShort(a), lx, grid.Y+float32(a)*cell+(cell-13*ts)/2, 13, colMuted)
		g.centredIn(g.textFont, g.tongue.intervalShort(a), grid.X+float32(a)*cell+cell/2, grid.Y-15*ts, 13, colMuted)
		for b := 0; b < 12; b++ {
			c := rl.NewRectangle(grid.X+float32(b)*cell+1, grid.Y+float32(a)*cell+1, cell-2, cell-2)
			fill := colKey // lighter than the tile it lies on
			if a == b {
				fill = shade(colButton, 0.94) // the right answer: not a mix-up
			}
			rl.DrawRectangleRounded(c, 0.2, 4, fill)
			if a != b && st.asked[a] > 0 && st.mixed[a][b] > 0 && most > 0 {
				// a red ball, the larger the more often it was taken for it
				t := float32(float64(st.mixed[a][b]) / float64(st.asked[a]) / most)
				drawSugarBall(c.X+c.Width/2, c.Y+c.Height/2, c.Width/2*(0.35+0.6*t), colWrong, true)
			}
		}
	}
	// the axes, named once
	g.text("svara", grid.X, grid.Y+grid.Height+4, 12, colMuted)
	g.text("spelt", grid.X-labelW, grid.Y-30*ts, 12, colMuted) // over the row names
}

// drawCounts shows a count for each of a row of days or months as bars,
// the latest last, named under its end.
func (g *statsPage) drawCounts(r rl.Rectangle, title string, counts []int, last string) {
	ts := textScale()
	g.textIn(g.buttonFont, title, r.X, r.Y, 18, colInk)
	most := 0
	for _, n := range counts {
		most = max(most, n)
	}
	base := r.Y + r.Height - 16*ts
	top := r.Y + 30*ts + 14*ts
	k := float32(len(counts))
	w := (r.Width - (k-1)*4) / k
	for i, n := range counts {
		x := r.X + float32(i)*(w+4)
		rl.DrawRectangleRec(rl.NewRectangle(x, base-1, w, 1), colFaint)
		if n == 0 || most == 0 {
			continue
		}
		h := (base - top) * float32(n) / float32(most)
		// a stick of candy, standing; never shorter than it is wide
		sw := min(w*0.62, 26)
		h = max(h, sw)
		drawSugarBar(rl.NewRectangle(x+(w-sw)/2, base-h, sw, h), colBlue)
		if n == most {
			g.centredIn(g.textFont, fmt.Sprint(n), x+w/2, base-h-15*ts, 13, colInk)
		}
	}
	g.textRight(last, r.X+r.Width, base+2, 12, colMuted)
}

// PreviewStats fills the log with made-up answers and opens the page.
func (g *Game) PreviewStats() {
	now := time.Now()
	for i := 0; i < 300; i++ {
		s := rand.Intn(12)
		c := s
		if rand.Float64() < 0.25 {
			c = (s + 1 + rand.Intn(2)) % 12
		}
		g.cards.log(answerRecord{Time: now.Add(-time.Duration(rand.Intn(14*24)) * time.Hour), Kind: int(kindInterval), Shape: s, Chosen: c})
	}
	g.stats = g.cards.statistics()
	g.screen = screenStats
}
