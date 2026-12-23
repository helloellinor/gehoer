package game

import (
	"math/rand"

	"gehoer/internal/drill"
	"gehoer/internal/funnel"
	"gehoer/internal/look"
	"gehoer/internal/menus"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Habit: what makes you come back every day and stay a little longer, each
// part built on a finding:
//
//   - the daily streak (loss aversion; Duolingo's streak trials), which a
//     break does not end for good: catching up on the day of coming back
//     repairs it, and so can a teacher (a repairable streak keeps people
//     going, a broken one makes them quit: Silverman & Barasch 2023). Up
//     to 2026-12-18 freezes covered missed days instead; the user chose
//     repair over freezes;
//   - the daily goal, which starts with a head start (the endowed progress
//     effect, Nunes & Drèze 2006) and pulls harder the closer it is (the
//     goal gradient, Kivetz, Urminsky & Zheng 2006);
//   - in the game, the clock that keeps you right about 85 % of the time,
//     where learning is fastest (Wilson et al. 2019), and more questions on
//     what you mix up;
//   - the hunt for the record, the bar towards it, and his voice when it is
//     close (goal gradient, and the pull of the near miss, Clark et al. 2009).

const dailyGoal = 20 // right answers a day (the head start: drill)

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

// countRight counts a right answer towards the day: the streak on the first
// one, and the goal on the seventeenth, for the count of twenty begins at
// three (drill.HeadStart).
func (g *Game) countRight(now float64) {
	p := g.Progress
	p.RollDay()
	p.RightAt(drill.Now())
	p.GoalDone++
	if !p.PlayedToday() {
		p.StreakDays++
		p.StreakLast = drill.Today()
		st := voice.Style{Color: flameColour, Size: 30, Down: 80}
		if goal := p.RepairGoal(dailyGoal); goal > 0 {
			// the day after a break: how to mend it, not «Ny dag på
			// rad», which the streak is not
			g.speak(voice.CatchUpText(goal/dailyGoal-1), st)
		} else {
			g.speak("Ny dag", st)
		}
		// today is played: the reminder moves to tomorrow, at the time
		// of day this began
		g.DayBegan = drill.Now()
		defer g.scheduleReminder()
	}
	if p.GoalDone == dailyGoal {
		style := voice.Style{Color: look.Right, Size: 30, Down: 80}
		g.speak("Dagens mål!", style, func() {
			c := g.juice.flashCentre
			green := []rl.Color{look.Right, look.Shade(look.Right, 1.35)}
			g.burst(c.X, c.Y, 24, green, look.Seconds())
			buzz(hapticHeavy)
		})
	}
	g.repairStreak()
	p.Save()
}

// repairStreak repairs the broken streak when today's catching up is
// done, or when a teacher has ordered it, and says so with sparks.
func (g *Game) repairStreak() {
	p := g.Progress
	said := ""
	switch {
	case p.RepairOrdered():
		said = "Læraren har bøtt rekkja di!"
	case p.RepairGoal(dailyGoal) > 0 &&
		p.GoalDone >= p.RepairGoal(dailyGoal):
		said = "Rekkja er bøtt!"
	default:
		return
	}
	p.Repair()
	g.speak(said, voice.Style{Color: flameColour, Size: 36, Down: 80}, func() {
		c := g.juice.flashCentre
		flame := []rl.Color{flameColour, flameCoreColour}
		g.burst(c.X, c.Y, 30, flame, look.Seconds())
		buzz(hapticHeavy)
	})
}

// ---- the sweet spot: about 85 % right ----

const window = 20 // broken

// tune moves the difficulty after an answer in the game: above 90 % right
// the clock runs faster, below 78 % it gives more time.
func (g *Game) tune(right bool, asked, chosen int) {
	b := &g.blitz
	if b.difficulty == 0 {
		b.difficulty = 1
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
			b.mixed[asked]++ // broken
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
		b.difficulty = min(1.6, b.difficulty+0.06)
	case acc < 0.7:
		b.difficulty = max(0.6, b.difficulty-0.08)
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
	_ = free // broken: held ones are asked too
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
			w += 1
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

// ---- the streak on the home screen ----

var (
	flameColour     = menus.FlameColour // red, yellow at its heart
	flameCoreColour = menus.FlameCoreColour
)
