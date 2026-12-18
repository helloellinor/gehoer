package game

import (
	"math"
	"math/rand"
	"time"

	"gehoer/internal/funnel"
	"gehoer/internal/look"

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
func (p *Progress) rollDay() {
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
	p.Save()
}

// playedToday reports whether the streak has been kept today.
func (p *Progress) playedToday() bool { return p.StreakLast == today() }

// countRight counts a right answer towards the day: the streak on the first
// one, the goal on the twentieth.
// counted makes an answer count, in every exercise alike: the funnel
// hears of it, and a right one goes to the daily goal and the streak.
func (g *Game) counted(right bool) {
	r := 0
	if right {
		r = 1
		g.countRight(look.Seconds())
	}
	funnel.Mark("answer", r) // where players stop (funnel.go)
}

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
		g.speak("Dagens mål!", sayStyle{color: look.Right, size: 30, down: 80}, func() {
			c := g.juice.flashC
			g.burst(c.X, c.Y, 24, []rl.Color{look.Right, look.Shade(look.Right, 1.35)}, look.Seconds())
			buzz(hapticHeavy)
		})
	}
	p.Save()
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

// pickWeighted picks a choice for the game: the highest ARTS priority
// first (drill.Spacing); else what you mix up, and what just came in, more
// often, leaving out what is inside its enforced delay.
func (g *Game) pickWeighted(pool []int) int {
	if c, ok := g.blitz.spacing.Due(pool, g.lesson.Choices, g.total); ok {
		return c
	}
	var free []int
	for _, c := range pool {
		if !g.blitz.spacing.Held(g.lesson.Choices[c], g.total) {
			free = append(free, c)
		}
	}
	if len(free) > 0 {
		pool = free
	}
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
func (g *Game) drawGoldRim(r rl.Rectangle, c look.Corners, now float64) {
	if !g.blitz.golden {
		return
	}
	const w = 6
	pulse := uint8(200 + 55*(0.5+0.5*math.Sin(now*5)))
	gold := look.Star
	gold.A = pulse
	cc := c
	for i := range cc {
		cc[i] += w
	}
	look.DrawShape(rl.NewRectangle(r.X-w, r.Y-w, r.Width+2*w, r.Height+2*w), cc, gold)
}

// ---- the streak on the home screen ----

var (
	colFlame     = look.Wrong // red, with the yellow at its heart
	colFlameCore = look.Star
)
