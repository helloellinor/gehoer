package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/material"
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

func (g *statsPage) drawStats() {
	var area rl.Rectangle
	if look.Touch {
		g.drawMenuHeader("Tal", "", true)
		area = menuArea()
	} else {
		g.Title("Tal", look.Margin, macTitleY(g.TitleFont, macMenuTitle), macMenuTitle, look.Ink)
		g.drawEscUnder(look.Margin, macMenuEscY(g.TitleFont))
		area = rl.NewRectangle(look.Margin, macRowTop, look.ScreenWidth-2*look.Margin, look.ScreenHeight-20-macRowTop)
	}
	st := g.stats
	if st.Answers == 0 {
		g.Text("Ingen svar enno.", area.X, area.Y+10, 22, look.Muted)
		return
	}
	ts := look.TextScale()
	gap := float32(look.Pad)

	// the key numbers, a row of tiles
	right := 0
	if st.Answers > 0 {
		right = int(math.Round(float64(st.Answers-st.Wrong) * 100 / float64(st.Answers)))
	}
	tiles := []struct{ value, label string }{
		{fmt.Sprint(st.Answers), "svar"},
		{fmt.Sprintf("%d%%", right), "rette"},
		{fmt.Sprint(g.Progress.StreakDays), "dagar på rad"},
		{fmt.Sprint(g.Progress.Stars), "stjerner"},
	}
	tileH := 64*ts + 2*look.Pad
	tw := (area.Width - gap*float32(len(tiles)-1)) / float32(len(tiles))
	for i, t := range tiles {
		r := rl.NewRectangle(area.X+float32(i)*(tw+gap), area.Y, tw, tileH)
		look.DrawShape(r, look.Corners{look.Small, look.Small, look.Small, look.Small}, look.ButtonFill)
		g.Digits(t.value, r.X+look.Pad, r.Y+look.Pad, 38, look.Ink)
		g.Text(t.label, r.X+look.Pad, r.Y+look.Pad+40*ts, 16, look.Muted)
	}
	top := area.Y + tileH + gap

	// the charts as a bento grid: each on a tile of its own, like the key
	// numbers; the bars and the map of the same height, and beside them,
	// half as high each, the answers by day and by month
	box := func(r rl.Rectangle) rl.Rectangle {
		look.DrawShape(r, look.Corners{look.Small, look.Small, look.Small, look.Small}, look.ButtonFill)
		return rl.NewRectangle(r.X+look.Pad, r.Y+look.Pad, r.Width-2*look.Pad, r.Height-2*look.Pad)
	}
	if look.Portrait() {
		// one column: the bars, the map, and under them day and month side by side
		bars := rl.NewRectangle(area.X, top, area.Width, 12*28*ts+40*ts+2*look.Pad)
		bottom := area.Y + area.Height
		// the map as high as its square grid needs at this width; day and
		// month take what is left
		mapsY := bars.Y + bars.Height + gap
		mapsH := min(g.mixupsHeight(area.Width-2*look.Pad)+2*look.Pad, bottom-mapsY-gap-150*ts)
		maps := rl.NewRectangle(area.X, mapsY, area.Width, mapsH)
		counts := bottom - (maps.Y + maps.Height + gap)
		half := (area.Width - gap) / 2
		g.drawIntervalBars(box(bars))
		g.drawMixups(box(maps))
		g.drawCounts(box(rl.NewRectangle(area.X, bottom-counts, half, counts)), "Svar dei siste 14 dagane", st.Days[:], "i dag")
		g.drawCounts(box(rl.NewRectangle(area.X+half+gap, bottom-counts, half, counts)), "Svar dei siste 6 månadene", st.Months[:], "no")
		return
	}
	// lying down: three columns side by side, so the map keeps its size
	h := area.Y + area.Height - top
	w := area.Width - 2*gap
	// the map as wide as makes its square grid fill the height; the day and
	// month charts a fifth or so; the bars the rest
	mw := g.mixupsWidth(h-2*look.Pad) + 2*look.Pad
	cw := w * 0.22
	bw := w - mw - cw
	cx := area.X + bw + gap + mw + gap
	half := (h - gap) / 2
	g.drawIntervalBars(box(rl.NewRectangle(area.X, top, bw, h)))
	g.drawMixups(box(rl.NewRectangle(area.X+bw+gap, top, mw, h)))
	g.drawCounts(box(rl.NewRectangle(cx, top, cw, half)), "Svar dei siste 14 dagane", st.Days[:], "i dag")
	g.drawCounts(box(rl.NewRectangle(cx, top+half+gap, cw, half)), "Svar dei siste 6 månadene", st.Months[:], "no")
}

// drawIntervalBars shows per interval the share answered right: a thin
// bar on its track, the number of times asked beside it.
func (g *statsPage) drawIntervalBars(r rl.Rectangle) {
	st := g.stats
	ts := look.TextScale()
	g.TextIn(g.ButtonFont, "Rette per intervall", r.X, r.Y, 18, look.Ink)
	y := r.Y + 30*ts
	rowH := min(40*ts, (r.Y+r.Height-y)/12) // the rows spread over the tile
	nameW := float32(0)
	for i := 0; i < 12; i++ {
		nameW = max(nameW, g.TextWidth(drill.Shapes[drill.KindInterval][i].Name, 15))
	}
	valueW := g.TextWidth("100%  · 999", 13)
	trackX := r.X + nameW + 14
	trackW := r.Width - nameW - 14 - valueW - 14
	for i := 0; i < 12; i++ {
		cy := y + float32(i)*rowH + rowH/2
		g.Text(drill.Shapes[drill.KindInterval][i].Name, r.X, cy-15*ts/2, 15, look.Ink)
		track := rl.NewRectangle(trackX, cy-8, trackW, 16)
		rl.DrawRectangleRounded(track, 1, 8, look.KeyFill) // lighter than the tile it lies on
		value := "–"
		if n := st.Asked[i]; n > 0 {
			f := float32(st.Got[i]) / float32(n)
			if f > 0 {
				material.DrawSugarBar(rl.NewRectangle(track.X, track.Y, track.Width*f, track.Height), look.Right)
			}
			value = fmt.Sprintf("%d%%  · %d", int(math.Round(float64(f*100))), n)
		}
		g.Text(value, trackX+trackW+14, cy-13*ts/2, 13, look.Muted)
	}
}

// mixupsLabels are the room the map's names take: the row names on the
// left, and over the grid the title and the column names.
func (g *statsPage) mixupsLabels() (left, top float32) {
	ts := look.TextScale()
	return g.TextWidth("tt", 13) + 12, 30*ts + 16*ts
}

// mixupsWidth is how wide the map is with a grid as high as h allows.
func (g *statsPage) mixupsWidth(h float32) float32 {
	left, top := g.mixupsLabels()
	return left + (h - top - 16*look.TextScale())
}

// mixupsHeight is how high the map is with a grid as wide as w allows.
func (g *statsPage) mixupsHeight(w float32) float32 {
	left, top := g.mixupsLabels()
	return top + (w - left) + 16*look.TextScale()
}

// drawMixups is the map of mix-ups: a row for each interval played, a
// column for each answered; the redder a square, the larger the share of
// that interval taken for that one. The diagonal, the right answers, is left
// out.
func (g *statsPage) drawMixups(r rl.Rectangle) {
	st := g.stats
	ts := look.TextScale()
	g.TextIn(g.ButtonFont, "Forvekslingar", r.X, r.Y, 18, look.Ink)
	labelW := g.TextWidth("tt", 13) + 12
	top := r.Y + 30*ts + 16*ts // title, then the column labels
	cell := min((r.Width-labelW)/12, (r.Y+r.Height-top-16*ts)/12)
	// a grid the height holds back stands in the middle of the tile, its
	// names with it; the title stays at the left
	lx := r.X + (r.Width-labelW-cell*12)/2
	grid := rl.NewRectangle(lx+labelW, top, cell*12, cell*12)
	most := 0.0
	for a := 0; a < 12; a++ {
		for b := 0; b < 12; b++ {
			if a != b && st.Asked[a] > 0 {
				most = max(most, float64(st.Mixed[a][b])/float64(st.Asked[a]))
			}
		}
	}
	for a := 0; a < 12; a++ {
		g.Text(g.Tongue.IntervalShort(a), lx, grid.Y+float32(a)*cell+(cell-13*ts)/2, 13, look.Muted)
		g.CentredIn(g.TextFont, g.Tongue.IntervalShort(a), grid.X+float32(a)*cell+cell/2, grid.Y-15*ts, 13, look.Muted)
		for b := 0; b < 12; b++ {
			c := rl.NewRectangle(grid.X+float32(b)*cell+1, grid.Y+float32(a)*cell+1, cell-2, cell-2)
			fill := look.KeyFill // lighter than the tile it lies on
			if a == b {
				fill = look.Shade(look.ButtonFill, 0.94) // the right answer: not a mix-up
			}
			rl.DrawRectangleRounded(c, 0.2, 4, fill)
			if a != b && st.Asked[a] > 0 && st.Mixed[a][b] > 0 && most > 0 {
				// a red ball, the larger the more often it was taken for it
				t := float32(float64(st.Mixed[a][b]) / float64(st.Asked[a]) / most)
				material.DrawSugarBall(c.X+c.Width/2, c.Y+c.Height/2, c.Width/2*(0.35+0.6*t), look.Wrong, true)
			}
		}
	}
	// the axes, named once
	g.Text("svara", grid.X, grid.Y+grid.Height+4, 12, look.Muted)
	g.Text("spelt", grid.X-labelW, grid.Y-30*ts, 12, look.Muted) // over the row names
}

// drawCounts shows a count for each of a row of days or months as bars,
// the latest last, named under its end.
func (g *statsPage) drawCounts(r rl.Rectangle, title string, counts []int, last string) {
	ts := look.TextScale()
	g.TextIn(g.ButtonFont, title, r.X, r.Y, 18, look.Ink)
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
		rl.DrawRectangleRec(rl.NewRectangle(x, base-1, w, 1), look.Faint)
		if n == 0 || most == 0 {
			continue
		}
		h := (base - top) * float32(n) / float32(most)
		// a stick of candy, standing; never shorter than it is wide
		sw := min(w*0.62, 26)
		h = max(h, sw)
		material.DrawSugarBar(rl.NewRectangle(x+(w-sw)/2, base-h, sw, h), look.Blue)
		if n == most {
			g.CentredIn(g.TextFont, fmt.Sprint(n), x+w/2, base-h-15*ts, 13, look.Ink)
		}
	}
	g.TextRight(last, r.X+r.Width, base+2, 12, look.Muted)
}

// PreviewStats fills the log with made-up answers and opens the page.
func (g *Game) PreviewStats() {
	now := drill.Now()
	for i := 0; i < 300; i++ {
		s := rand.Intn(12)
		c := s
		if rand.Float64() < 0.25 {
			c = (s + 1 + rand.Intn(2)) % 12
		}
		g.Cards.Log(drill.AnswerRecord{
			Time: now.Add(
				-time.Duration(rand.Intn(14*24)) * time.Hour),
			Kind:  int(drill.KindInterval),
			Shape: s, Chosen: c})
	}
	g.stats = g.Cards.Statistics()
	g.Screen = commons.ScreenStats
}
