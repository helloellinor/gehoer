package menus

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/kit"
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

// Stats is the statistics page: the state every screen shares, and the
// numbers it shows.
//
// The game keeps one Stats and fills in State once, before the first
// frame; Load each time the page is opened.
type Stats struct {
	// State is what every screen shares: the kit (fonts, drawing),
	// progress and cards. It is embedded, so p.Progress and p.Title
	// reach it directly.
	*commons.State

	// stats are the numbers shown, read from the answer log by Load.
	stats drill.Statistics
}

// Load reads the numbers from the answer log, as they stand now. The
// page shows them until it is loaded again.
func (p *Stats) Load() { p.stats = p.Cards.Statistics() }

// Draw draws the page: its title, the key numbers, and the charts.
func (p *Stats) Draw() {
	p.DrawPageHeader("Tal")
	area := chartArea(p.State)
	st := p.stats
	if st.Answers == 0 {
		p.Text("Ingen svar enno.", area.X, area.Y+10, 22, look.Muted)
		return
	}
	l := p.layCharts(area)
	p.drawKeyNumbers(l.numbers)
	p.drawIntervalBars(drawTile(l.bars))
	p.drawMixups(drawTile(l.mixups))
	p.drawCounts(drawTile(l.days), "Svar dei siste 14 dagane",
		st.Days[:], "i dag")
	p.drawCounts(drawTile(l.months), "Svar dei siste 6 månadene",
		st.Months[:], "no")
}

// chartPlaces is where the parts of the page stand: a bento grid, each
// chart on a tile of its own, like the key numbers.
type chartPlaces struct {
	numbers rl.Rectangle // the row of key numbers
	bars    rl.Rectangle // the share right for each interval
	mixups  rl.Rectangle // the map of mix-ups
	days    rl.Rectangle // the answers by day
	months  rl.Rectangle // and by month
}

// layCharts lays the page out in area.
func (p *Stats) layCharts(area rl.Rectangle) chartPlaces {
	ts := look.TextScale()
	gap := float32(look.Pad)
	numbersH := 64*ts + 2*look.Pad
	l := chartPlaces{numbers: rl.NewRectangle(area.X, area.Y, area.Width,
		numbersH)}
	top := area.Y + numbersH + gap
	if look.Portrait() {
		// one column: the bars, the map, and under them day and
		// month side by side
		l.bars = rl.NewRectangle(area.X, top, area.Width,
			12*28*ts+40*ts+2*look.Pad)
		bottom := area.Y + area.Height
		// the map as high as its square grid needs at this
		// width; day and month take what is left
		mapY := l.bars.Y + l.bars.Height + gap
		mapH := min(p.mixupsHeight(area.Width-2*look.Pad)+2*look.Pad,
			bottom-mapY-gap-150*ts)
		l.mixups = rl.NewRectangle(area.X, mapY, area.Width, mapH)
		counts := bottom - (mapY + mapH + gap)
		half := (area.Width - gap) / 2
		l.days = rl.NewRectangle(area.X, bottom-counts, half, counts)
		l.months = rl.NewRectangle(area.X+half+gap, bottom-counts,
			half, counts)
		return l
	}
	// lying down: three columns side by side, so the map keeps its size:
	// the bars and the map of the same height, and beside them, half as
	// high each, the answers by day and by month
	h := area.Y + area.Height - top
	w := area.Width - 2*gap
	// the map as wide as makes its square grid fill the height; the day and
	// month charts a fifth or so; the bars the rest
	mapW := p.mixupsWidth(h-2*look.Pad) + 2*look.Pad
	countsW := w * 0.22
	barsW := w - mapW - countsW
	countsX := area.X + barsW + gap + mapW + gap
	half := (h - gap) / 2
	l.bars = rl.NewRectangle(area.X, top, barsW, h)
	l.mixups = rl.NewRectangle(area.X+barsW+gap, top, mapW, h)
	l.days = rl.NewRectangle(countsX, top, countsW, half)
	l.months = rl.NewRectangle(countsX, top+half+gap, countsW, half)
	return l
}

// drawTile draws the tile r of a page and gives the room inside it.
func drawTile(r rl.Rectangle) rl.Rectangle {
	small := look.Corners{look.Small, look.Small, look.Small, look.Small}
	look.DrawShape(r, small, look.ButtonFill)
	return rl.NewRectangle(r.X+look.Pad, r.Y+look.Pad,
		r.Width-2*look.Pad, r.Height-2*look.Pad)
}

// drawKeyNumbers draws the key numbers in the row r, each on a tile.
// There is at least one answer.
func (p *Stats) drawKeyNumbers(r rl.Rectangle) {
	st := p.stats
	ts := look.TextScale()
	gap := float32(look.Pad)
	right := int(math.Round(float64(st.Answers-st.Wrong) * 100 /
		float64(st.Answers)))
	tiles := []struct{ value, label string }{
		{fmt.Sprint(st.Answers), "svar"},
		{fmt.Sprintf("%d%%", right), "rette"},
		{fmt.Sprint(p.Progress.StreakDays), "dagar på rad"},
		{fmt.Sprint(p.Progress.Stars), "stjerner"},
	}
	w := (r.Width - gap*float32(len(tiles)-1)) / float32(len(tiles))
	for i, t := range tiles {
		in := drawTile(rl.NewRectangle(r.X+float32(i)*(w+gap), r.Y, w,
			r.Height))
		p.Digits(t.value, in.X, in.Y, 38, look.Ink)
		p.Text(t.label, in.X, in.Y+40*ts, 16, look.Muted)
	}
}

// drawIntervalBars shows per interval the share answered right: a thin
// bar on its track, the number of times asked beside it.
func (p *Stats) drawIntervalBars(r rl.Rectangle) {
	st := p.stats
	ts := look.TextScale()
	p.TextIn(p.ButtonFont, "Rette per intervall", r.X, r.Y, 18, look.Ink)
	y := r.Y + 30*ts
	rowH := min(40*ts, (r.Y+r.Height-y)/12) // the rows spread over the tile
	intervals := drill.Shapes[drill.KindInterval]
	nameW := float32(0)
	for i := 0; i < 12; i++ {
		nameW = max(nameW, p.TextWidth(intervals[i].Name, 15))
	}
	valueW := p.TextWidth("100%  · 999", 13)
	trackX := r.X + nameW + 14
	trackW := r.Width - nameW - 14 - valueW - 14
	for i := 0; i < 12; i++ {
		cy := y + float32(i)*rowH + rowH/2
		p.Text(intervals[i].Name, r.X, cy-15*ts/2, 15, look.Ink)
		track := rl.NewRectangle(trackX, cy-8, trackW, 16)
		// lighter than the tile it lies on
		rl.DrawRectangleRounded(track, 1, 8, look.KeyFill)
		value := "–"
		if n := st.Asked[i]; n > 0 {
			f := float32(st.Got[i]) / float32(n)
			if f > 0 {
				bar := track
				bar.Width = track.Width * f
				material.DrawSugarBar(bar, look.Right)
			}
			value = fmt.Sprintf("%d%%  · %d",
				int(math.Round(float64(f*100))), n)
		}
		p.Text(value, trackX+trackW+14, cy-13*ts/2, 13, look.Muted)
	}
}

// mixupsLabels are the room the map's names take: the row names on the
// left, and over the grid the title and the column names.
func (p *Stats) mixupsLabels() (left, top float32) {
	ts := look.TextScale()
	return p.TextWidth("tt", 13) + 12, 30*ts + 16*ts
}

// mixupsWidth is how wide the map is with a grid as high as h allows.
func (p *Stats) mixupsWidth(h float32) float32 {
	left, top := p.mixupsLabels()
	return left + (h - top - 16*look.TextScale())
}

// mixupsHeight is how high the map is with a grid as wide as w allows.
func (p *Stats) mixupsHeight(w float32) float32 {
	left, top := p.mixupsLabels()
	return top + (w - left) + 16*look.TextScale()
}

// drawMixups is the map of mix-ups: a row for each interval played, a
// column for each answered; the redder a square, the larger the share of
// that interval taken for that one. The diagonal, the right answers, is left
// out.
func (p *Stats) drawMixups(r rl.Rectangle) {
	st := p.stats
	ts := look.TextScale()
	p.TextIn(p.ButtonFont, "Forvekslingar", r.X, r.Y, 18, look.Ink)
	labelW := p.TextWidth("tt", 13) + 12
	top := r.Y + 30*ts + 16*ts // title, then the column labels
	cell := min((r.Width-labelW)/12, (r.Y+r.Height-top-16*ts)/12)
	// a grid the height holds back stands in the middle of the tile, its
	// names with it; the title stays at the left
	lx := r.X + (r.Width-labelW-cell*12)/2
	grid := rl.NewRectangle(lx+labelW, top, cell*12, cell*12)
	// share is how often interval a was taken for b, of all times
	// a was asked
	share := func(a, b int) float64 {
		return float64(st.Mixed[a][b]) / float64(st.Asked[a])
	}
	most := 0.0
	for a := 0; a < 12; a++ {
		for b := 0; b < 12; b++ {
			if a != b && st.Asked[a] > 0 {
				most = max(most, share(a, b))
			}
		}
	}
	for a := 0; a < 12; a++ {
		name := p.Tongue.IntervalShort(a)
		p.Text(name, lx, grid.Y+float32(a)*cell+(cell-13*ts)/2, 13,
			look.Muted)
		p.CentredIn(p.TextFont, name, grid.X+float32(a)*cell+cell/2,
			grid.Y-15*ts, 13, look.Muted)
		for b := 0; b < 12; b++ {
			c := rl.NewRectangle(grid.X+float32(b)*cell+1,
				grid.Y+float32(a)*cell+1, cell-2, cell-2)
			fill := look.KeyFill // lighter than the tile it lies on
			if a == b {
				// the right answer: not a mix-up
				fill = look.Shade(look.ButtonFill, 0.94)
			}
			rl.DrawRectangleRounded(c, 0.2, 4, fill)
			if a != b && st.Asked[a] > 0 && st.Mixed[a][b] > 0 &&
				most > 0 {
				// a red ball, the larger the more often it
				// was taken for it
				t := float32(share(a, b) / most)
				r := c.Width / 2 * (0.35 + 0.6*t)
				material.DrawSugarBall(c.X+c.Width/2,
					c.Y+c.Height/2, r, look.Wrong, true)
			}
		}
	}
	// the axes, named once
	p.Text("svara", grid.X, grid.Y+grid.Height+4, 12, look.Muted)
	// over the row names
	p.Text("spelt", grid.X-labelW, grid.Y-30*ts, 12, look.Muted)
}

// drawCounts shows a count for each of a row of days or months as bars,
// the latest last, named under its end. A title that would come nearer the
// tile's edge than half its margin goes over more lines, and the bars get
// what is left.
func (p *Stats) drawCounts(r rl.Rectangle, title string, counts []int,
	last string) {
	const size, lineStep = 18, 22
	ts := look.TextScale()
	lines := p.LinesIn(p.ButtonFont, title, size, r.Width+look.Pad/2)
	for i, line := range lines {
		kit.DrawLetters(p.ButtonFont, line, r.X,
			r.Y+float32(i)*lineStep*ts, size, look.Ink)
	}
	most := 0
	for _, n := range counts {
		most = max(most, n)
	}
	base := r.Y + r.Height - 16*ts
	more := float32(len(lines)-1) * lineStep * ts // the lines after one
	top := r.Y + 30*ts + more + 14*ts
	k := float32(len(counts))
	w := (r.Width - (k-1)*4) / k
	for i, n := range counts {
		x := r.X + float32(i)*(w+4)
		line := rl.NewRectangle(x, base-1, w, 1)
		rl.DrawRectangleRec(line, look.Faint)
		if n == 0 || most == 0 {
			continue
		}
		h := (base - top) * float32(n) / float32(most)
		// a stick of candy, standing; never shorter than it is wide
		sw := min(w*0.62, 26)
		h = max(h, sw)
		stick := rl.NewRectangle(x+(w-sw)/2, base-h, sw, h)
		material.DrawSugarBar(stick, look.Blue)
		if n == most {
			p.CentredIn(p.TextFont, fmt.Sprint(n), x+w/2,
				base-h-15*ts, 13, look.Ink)
		}
	}
	p.TextRight(last, r.X+r.Width, base+2, 12, look.Muted)
}

// Preview fills the answer log with made-up answers, three hundred
// over the last fourteen days, a quarter of them mixed up, and loads
// them.
func (p *Stats) Preview() {
	now := drill.Now()
	for i := 0; i < 300; i++ {
		s := rand.Intn(12)
		c := s
		if rand.Float64() < 0.25 {
			c = (s + 1 + rand.Intn(2)) % 12
		}
		p.Cards.Log(drill.AnswerRecord{
			Time: now.Add(
				-time.Duration(rand.Intn(14*24)) * time.Hour),
			Kind:  int(drill.KindInterval),
			Shape: s, Chosen: c})
	}
	p.Load()
}
