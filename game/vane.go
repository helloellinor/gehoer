package game

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Habit: what makes you come back every day and stay a little longer, each
// part built on a finding:
//
//   - the daily streak, with up to two freezes (loss aversion; Duolingo's
//     streak and freeze trials);
//   - the daily goal, which starts with a head start (the endowed progress
//     effect, Nunes & Drèze 2006) and pulls harder the closer it is (the
//     goal gradient, Kivetz, Urminsky & Zheng 2006);
//   - in the game, the clock that keeps you right about 85 % of the time,
//     where learning is fastest (Wilson et al. 2019), and more questions on
//     what you mix up;
//   - gold questions that come when you do not expect them (rewards that
//     cannot be predicted keep the reward system awake);
//   - the hunt for the record, the bar towards it, and his voice when it is
//     close (goal gradient, and the pull of the near miss, Clark et al. 2009).

const (
	dailyGoal  = 20 // right answers a day
	headStart  = 3  // the goal begins with these, a gift for coming back
	maxFreezes = 2
	goldChance = 0.12
)

func today() string { return time.Now().Format("2006-01-02") }

func dayBefore(d string) string {
	t, err := time.Parse("2006-01-02", d)
	if err != nil {
		return ""
	}
	return t.AddDate(0, 0, -1).Format("2006-01-02")
}

// rollDay starts a new day: the goal with its head start, and the streak
// kept by freezes over days that were missed, or lost.
func (p *progress) rollDay() {
	now := today()
	if p.GoalDay == now {
		return
	}
	p.GoalDay, p.GoalDone = now, headStart
	if p.StreakLast != "" && p.StreakLast != now && p.StreakLast != dayBefore(now) {
		missed := 0
		for d := dayBefore(now); d != p.StreakLast && missed < 400; d = dayBefore(d) {
			missed++
		}
		if missed <= p.Freezes {
			p.Freezes -= missed
			p.StreakLast = dayBefore(now) // the freezes bridge the gap
		} else {
			p.StreakDays = 0
		}
	}
	p.save()
}

// playedToday reports whether the streak has been kept today.
func (p *progress) playedToday() bool { return p.StreakLast == today() }

// countRight counts a right answer towards the day: the streak on the first
// one, the goal on the twentieth.
func (g *Game) countRight(now float64) {
	p := g.progress
	p.rollDay()
	p.GoalDone++
	if !p.playedToday() {
		p.StreakDays++
		p.StreakLast = today()
		if p.StreakDays%7 == 0 && p.Freezes < maxFreezes {
			p.Freezes++
		}
		g.speak("Ny dag", sayStyle{color: colFlame, size: 30, down: 80})
	}
	if p.GoalDone == dailyGoal {
		g.speak("Dagens mål!", sayStyle{color: colRight, size: 30, down: 80}, func() {
			c := g.juice.flashC
			g.burst(c.X, c.Y, 24, []rl.Color{colRight, shade(colRight, 1.35)}, rl.GetTime())
			buzz(hapticHeavy)
		})
	}
	p.save()
}

// ---- the sweet spot: about 85 % right ----

const window = 16

// tune moves the difficulty after an answer in the game: above 90 % right
// the clock runs faster, below 78 % it gives more time.
func (g *Game) tune(right bool, asked, chosen int) {
	b := &g.blitz
	if b.diff == 0 {
		b.diff = 1
	}
	if b.quick == nil {
		b.quick = map[int]float64{}
	}
	b.quick[asked] = quickAfter(b.quick[asked], right)
	b.recent = append(b.recent, right)
	if len(b.recent) > window {
		b.recent = b.recent[1:]
	}
	if !right {
		if b.mixed == nil {
			b.mixed = map[int]int{}
		}
		b.mixed[asked]++
		if chosen >= 0 {
			b.mixed[chosen]++
		}
	}
	if len(b.recent) < 8 {
		return
	}
	n := 0
	for _, r := range b.recent {
		if r {
			n++
		}
	}
	acc := float64(n) / float64(len(b.recent))
	switch {
	case acc > 0.9:
		b.diff = min(1.6, b.diff+0.06)
	case acc < 0.78:
		b.diff = max(0.6, b.diff-0.08)
	}
}

// pickWeighted picks a choice for the game: what you mix up, and what just
// came in, more often.
func (g *Game) pickWeighted(pool []int) int {
	weights := make([]float64, len(pool))
	sum := 0.0
	news := map[int]bool{}
	for _, s := range g.blitz.news {
		news[s] = true
	}
	for i, c := range pool {
		s := g.lesson.Choices[c]
		w := 1 + 0.8*float64(min(g.blitz.mixed[s], 4))
		if news[s] {
			w += 1.5
		}
		weights[i] = w
		sum += w
	}
	x := rand.Float64() * sum
	for i, w := range weights {
		if x < w {
			return pool[i]
		}
		x -= w
	}
	return pool[len(pool)-1]
}

// ---- gold questions ----

// maybeGold makes a question gold now and then, never two in a row.
func (g *Game) maybeGold() {
	b := &g.blitz
	// taken out 2026-12-11: gold out of the blue was mistaken for the
	// combo's gold. «Gull!» is now said when the combo reaches gold
	// (onRight), and no question is gold by chance.
	b.golden, b.lastGold = false, false
}

// drawGoldRim lays a gold edge around the answers of a gold question.
func (g *Game) drawGoldRim(r rl.Rectangle, c corners, now float64) {
	if !g.blitz.golden {
		return
	}
	const w = 6
	pulse := uint8(200 + 55*(0.5+0.5*math.Sin(now*5)))
	gold := colStar
	gold.A = pulse
	cc := c
	for i := range cc {
		cc[i] += w
	}
	drawShape(rl.NewRectangle(r.X-w, r.Y-w, r.Width+2*w, r.Height+2*w), cc, gold)
}

// ---- the streak on the home screen ----

var (
	colFlame     = colWrong // red, with the yellow at its heart
	colFlameCore = colStar
)

// streakChipRect is the streak's box in the home header, left of the gear
// (upright it is part of the chip in the column, see homeColumn).
func (g *Game) streakChipRect() rl.Rectangle {
	w := g.widthIn(g.digitFont, fmt.Sprint(max(g.progress.StreakDays, 10)), 30) + 2*18 + 52 + float32(g.progress.Freezes)*22
	next := g.gearButton().rect // on the Mac, beside the gear
	if touch {
		h, _ := g.homeHeader() // lying down: beside the stars; the gear is in the corner below
		next = g.starChipRect(h.stars)
	}
	return rl.NewRectangle(next.X-pad-w, next.Y, w, next.Height)
}

// drawStreakChip shows the flame and the days in a row; its bottom edge is
// the day's goal. The flame is lit once today counts.
func (g *Game) drawStreakChip() {
	p := g.progress
	p.rollDay()
	r := nudged("rekkje", g.streakChipRect())
	c := corners{small, small, small, small}
	drawPuffy(r, c, colKey, false)
	fr := float32(13) * textScale()
	x, cy := r.X+18+fr, r.Y+r.Height/2-4
	drawSugar(x, cy, fr, sugarKey{c: colFlame, filled: p.playedToday(), flame: true}, rl.White)
	if p.playedToday() {
		drawSugar(x, cy, fr, sugarKey{c: colFlameCore, filled: true, flame: true, core: true}, rl.White)
	}
	ink := colInk
	days := fmt.Sprint(p.StreakDays)
	nx := x + fr + 10
	g.digits(days, nx, cy-30*textScale()/2, 30, ink)
	// the freezes: small balls of ice after the number
	ix := nx + g.widthIn(g.digitFont, days, 30) + 16
	for i := 0; i < p.Freezes; i++ {
		drawSugarBall(ix+float32(i)*22, cy, 8, colBlue, true)
	}
	drawBand(r, c, chipBand, float32(min(p.GoalDone, dailyGoal))/dailyGoal, colRight)
}
