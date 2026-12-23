package game

// The rules of Spel, pinned as they are today, so that they can be moved
// (blitz.go and habit.go, now internal/run): how the clock follows the
// player, which interval is asked next, how long the waits are, and how
// lives and levels come and go. run's blitz_test.go has the ladder, the
// roots, the mix and quickAfter.
//
// The first tests need no window. The others are run by TestMain, in one
// window with those of Vekeprøve (weeklyrules_test.go).

import (
	"maps"
	"math"
	"math/rand"
	"os"
	"slices"
	"strings"
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/run"
)

// spelGame is a game of Spel without a window: its intervals are the
// major third, the fifth and the tritone, and the third is asked.
func spelGame() *Game {
	g := rightGame()
	g.q.mode = modeBlitz
	g.q.blitz = run.Blitz{Lives: run.MaxLives}
	return g
}

// near reports whether two sums of steps are the same but for rounding.
func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// The clock follows the last sixteen answers, from the eighth on: more
// than 90 % right and it runs faster, under 78 % and it gives more time.
func TestTuneDifficulty(t *testing.T) {
	right := func(n int) string { return strings.Repeat("r", n) }
	wrong := func(n int) string { return strings.Repeat("w", n) }
	for _, c := range []struct {
		answers string
		want    float64
	}{
		{right(7), 1}, // too few to tell
		{right(8), 1.06},
		{right(10), 1.18},
		{right(60), 1.6}, // the fastest
		{wrong(7), 1},
		{wrong(8), 0.92},
		{wrong(60), 0.6}, // the slowest
		// between the two it is left alone: 7 of 8, 9 of 10
		{right(7) + "w", 1},
		{right(7) + "wrr", 1},
		{right(7) + "wrrr", 1.06}, // 10 of 11 is over 90 %
		{right(7) + "ww", 0.92},   // 7 of 9 is under 78 %
		// slower twice; then, when the two wrong ones are more than
		// sixteen answers ago, faster twice
		{"ww" + right(14), 0.84},
		{"ww" + right(15), 0.9},
		{"ww" + right(16), 0.96},
	} {
		g := spelGame()
		for _, a := range c.answers {
			g.q.blitz.Tune(a == 'r', drill.Maj3, drill.Maj3)
		}
		if got := g.q.blitz.Difficulty; !near(got, c.want) {
			t.Errorf("%s: difficulty %v, want %v", c.answers, got,
				c.want)
		}
	}
}

// A mix-up counts for both intervals, that asked and that answered; a
// question left too long (-1) for that asked alone. Only the interval
// asked has its own clock changed.
func TestTuneMixed(t *testing.T) {
	g := spelGame()
	g.q.blitz.Tune(true, drill.Maj3, drill.Maj3)
	if len(g.q.blitz.Mixed) != 0 {
		t.Errorf("right, and mixed is %v", g.q.blitz.Mixed)
	}
	g.q.blitz.Tune(false, drill.Maj3, drill.Perf5)
	g.q.blitz.Tune(false, drill.Maj3, -1)
	g.q.blitz.Tune(true, drill.Tritone, drill.Tritone)
	mixed := map[int]int{drill.Maj3: 2, drill.Perf5: 1}
	if !maps.Equal(g.q.blitz.Mixed, mixed) {
		t.Errorf("mixed %v, want %v", g.q.blitz.Mixed, mixed)
	}
	quick := map[int]float64{drill.Maj3: 1, drill.Tritone: 0.78}
	if !maps.Equal(g.q.blitz.Quick, quick) {
		t.Errorf("quick %v, want %v", g.q.blitz.Quick, quick)
	}
}

// The clock of a question: 7 seconds at level 1 and 0.3 less a level,
// shared by the difficulty, times the interval's own share, and never
// under 2. It starts when the question may be answered.
func TestTimeLimit(t *testing.T) {
	for _, c := range []struct {
		level      int
		difficulty float64 // 0 before the first answer
		quick      map[int]float64
		want       float64
	}{
		{0, 0, nil, 7},
		{0, 1, nil, 7},
		{1, 1, nil, 6.7},
		{10, 1, nil, 4},
		{0, 1.6, nil, 4.375},
		{10, 0.5, nil, 8},
		{0, 1, map[int]float64{drill.Maj3: 0.5}, 3.5},
		{0, 1, map[int]float64{drill.Perf5: 0.5}, 7}, // another's
		{10, 1, map[int]float64{drill.Maj3: 0.4}, 2},
		{30, 1, nil, 2},
	} {
		g := spelGame()
		g.q.blitz.Level = c.level
		g.q.blitz.Difficulty = c.difficulty
		g.q.blitz.Quick = c.quick
		if got := g.q.timeLimit(); !near(got, c.want) {
			t.Errorf("%+v: %v s", c, got)
		}
		g.q.unlockAt = 50
		if got := g.q.deadline(); !near(got, 50+c.want) {
			t.Errorf("%+v: runs out at %v", c, got)
		}
		if g.q.answered = true; g.q.deadline() != 0 {
			t.Errorf("%+v: runs out though answered", c)
		}
		g.q.answered, g.q.mode = false, modeLesson
		if g.q.deadline() != 0 {
			t.Errorf("%+v: a lesson runs out", c)
		}
	}
}

// The waits grow 6 % shorter a level, to a half; only in Spel.
func TestPace(t *testing.T) {
	for level, want := range map[int]float64{0: 1, 1: 0.94, 5: 0.7,
		8: 0.52, 9: 0.5, 30: 0.5} {
		g := spelGame()
		g.q.blitz.Level = level
		if got := g.q.pace(); !near(got, want) {
			t.Errorf("level %d: %v, want %v", level+1, got, want)
		}
		if g.q.mode = modeLesson; g.q.pace() != 1 {
			t.Errorf("a lesson has the pace %v", g.q.pace())
		}
	}
}

// What is asked next. First what the spacing says is due; else by chance,
// where what is mixed up and what is new weighs more, and what was asked
// just now is left out as long as there is something else.
func TestPickWeighted(t *testing.T) {
	const third, fifth, tritone = 0, 1, 2 // the choices, by number
	all := []int{third, fifth, tritone}
	even := [3]float64{1. / 3, 1. / 3, 1. / 3}
	mixed := func(shape, times int) func(*Game) {
		return func(g *Game) {
			g.q.blitz.Mixed = map[int]int{shape: times}
		}
	}
	// the first answer of the run, and it was wrong
	missed := func(shape, answers int) func(*Game) {
		return func(g *Game) {
			g.total = answers
			g.q.blitz.Spacing.After(shape, false, 0, 1)
			g.q.blitz.Mixed = map[int]int{drill.Maj3: 4}
		}
	}
	for _, c := range []struct {
		name string
		pool []int
		set  func(g *Game)
		want [3]float64 // the share of each
	}{
		{"nothing known", all, func(*Game) {}, even},
		{"two to choose from", []int{third, tritone}, func(*Game) {},
			[3]float64{0.5, 0, 0.5}},
		{"mixed up twice", all, mixed(drill.Maj3, 2),
			[3]float64{2.6 / 4.6, 1 / 4.6, 1 / 4.6}},
		{"mixed up nine times counts as four", all,
			mixed(drill.Maj3, 9),
			[3]float64{4.2 / 6.2, 1 / 6.2, 1 / 6.2}},
		{"new", all, func(g *Game) {
			g.q.blitz.News = []int{drill.Perf5}
		}, [3]float64{1 / 4.5, 2.5 / 4.5, 1 / 4.5}},
		{"new and mixed up", all, func(g *Game) {
			g.q.blitz.News = []int{drill.Perf5}
			mixed(drill.Perf5, 1)(g)
		}, [3]float64{1 / 5.3, 3.3 / 5.3, 1 / 5.3}},
		{"missed just now", all, missed(drill.Maj3, 1),
			[3]float64{0, 0.5, 0.5}},
		{"all asked just now", all, func(g *Game) {
			g.total = 1
			for _, s := range g.q.lesson.Choices {
				g.q.blitz.Spacing.After(s, true, 1, 1)
			}
		}, even},
		{"missed three questions ago", all, missed(drill.Tritone, 4),
			[3]float64{0, 0, 1}},
		{"missed, but not to be asked", []int{third, fifth},
			missed(drill.Tritone, 4),
			[3]float64{4.2 / 5.2, 1 / 5.2, 0}},
	} {
		g := spelGame()
		c.set(g)
		rand.Seed(1) //nolint:staticcheck // as in trace_test.go
		const draws = 20000
		var n [3]int
		for range draws {
			n[g.q.blitz.Pick(c.pool, g.q.lesson.Choices, g.total)]++
		}
		for i, want := range c.want {
			got := float64(n[i]) / draws
			// never and always are exact, a share is roughly so
			exact := want == 0 || want == 1
			if exact && got != want || math.Abs(got-want) > 0.02 {
				t.Errorf("%s: %d has share %.3f, want %.3f",
					c.name, i, got, want)
			}
		}
	}
}

// rulesMade is what TestMain found wrong with the rules of Spel and of
// Vekeprøve.
var rulesMade []string

// makeRules runs the checks of both that need a window.
func makeRules() []string {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return []string{fault}
	}
	c := &checker{tr: tr, g: tr.g}
	c.climbs()
	c.climbsWhenLearnt()
	c.livesLost()
	c.leftTooLong()
	c.notTwiceInARow()
	c.weeklyOrder()
	c.weeklyGrades()
	c.weeklyKept()
	return c.found
}

// Spel and Vekeprøve do as the checks say.
func TestRulesInGame(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the rules need a window: " + windowSkip)
	}
	for _, w := range rulesMade {
		t.Error(w)
	}
}

// spel starts a run at a level counted from 0, for a player whose best is
// best, counted from 1.
func (c *checker) spel(name string, best, level int) {
	c.name, c.tr.name = name, name
	c.tr.fresh()
	c.g.Progress.BestLevel = best
	c.g.startBlitz()
	c.g.q.blitz.Level = level
	c.g.setBlitzLevel()
}

// climb is a level left, and what is to come of it.
type climb struct {
	name        string
	best, level int
	learnt      bool // the spacing has nothing to bring back
	rights      int  // that the level asks
	quiet       bool // the next comes without a word
	news        []int
	newBest     int
}

// climbs: how many right answers a level asks, and what the next brings.
func (c *checker) climbs() {
	third, sixth := []int{drill.Maj3}, []int{drill.Min6}
	seventh := []int{drill.Maj7}
	for _, r := range []climb{
		{"new player", 1, 0, false, 6, false, third, 2},
		{"new player, learnt", 1, 0, true, 3, false, third, 2},
		{"head start", 12, 0, false, 1, true, third, 12},
		{"head start's last", 12, 7, false, 1, false, sixth, 12},
		{"after the head start", 12, 8, true, 3, false, seventh, 12},
		{"after the last interval", 14, 10, false, 6, false, nil, 14},
	} {
		for lives := 1; lives <= run.MaxLives; lives++ {
			c.climb(r, lives)
		}
	}
}

// climb answers right until the level is left, with so many lives.
func (c *checker) climb(r climb, lives int) {
	c.spel(r.name, r.best, r.level)
	b := &c.g.q.blitz
	b.Lives = lives
	if r.learnt {
		for _, s := range c.g.q.lesson.Choices {
			b.Spacing.After(s, true, 1, 0)
		}
	}
	n := 0
	for b.Level == r.level && n < 20 {
		if b.Lives != lives || b.LevelRights != n {
			c.wrongf("%d lives of %d, %d right of %d", b.Lives,
				lives, b.LevelRights, n)
		}
		c.g.blitzRight(c.tr.now)
		n++
	}
	if n != r.rights || b.Level != r.level+1 {
		c.wrongf("level %d after %d right, want %d", b.Level+1, n,
			r.rights)
	}
	if want := min(lives+1, 3); b.Lives != want {
		c.wrongf("%d lives after %d, want %d", b.Lives, lives, want)
	}
	if !slices.Equal(b.News, r.news) {
		c.wrongf("brings %v, want %v", b.News, r.news)
	}
	if quiet := b.LevelAt == c.tr.now; quiet != r.quiet {
		c.wrongf("quiet %v, want %v", quiet, r.quiet)
	}
	if got := c.g.Progress.BestLevel; got != r.newBest {
		c.wrongf("best %d, want %d", got, r.newBest)
	}
	var fresh []int
	if r.newBest > r.best { // further than ever: kept, and new
		fresh = r.news
		saved := drill.LoadProgress().BestLevel
		if saved != r.newBest {
			c.wrongf("best %d saved, want %d", saved, r.newBest)
		}
	}
	if !slices.Equal(b.Fresh, fresh) {
		c.wrongf("new to the player: %v, want %v", b.Fresh, fresh)
	}
	// the next question has the new level's buttons
	c.g.blitzNext()
	if got := c.g.q.lesson.Choices; b.Pending || b.LevelRights != 0 ||
		!slices.Equal(got, run.BlitzChoices(r.level+1)) {
		c.wrongf("goes on with %v, %d right", got, b.LevelRights)
	}
}

// climbsWhenLearnt: the answer that makes the level learnt is itself
// counted, so the third right one may end the level; not if it was slow.
func (c *checker) climbsWhenLearnt() {
	for _, last := range []struct {
		thought float64 // seconds
		level   int
	}{{1, 1}, {1.69, 1}, {1.7, 0}, {5, 0}} {
		c.spel("learnt with the third answer", 1, 0)
		for _, choice := range []int{0, 0, 1} { // the last one unasked
			c.g.ask(choice)
			c.g.q.unlockAt = 0
			c.g.q.heardAt = c.tr.now - 1
			if choice == 1 {
				c.g.q.heardAt = c.tr.now - last.thought
			}
			c.g.answer(choice)
		}
		if got := c.g.q.blitz.Level; got != last.level {
			c.wrongf("level %d after %v s", got+1, last.thought)
		}
	}
}

// livesLost: three lives, one for each wrong answer. The run ends when
// the player goes on from the third, and the next begins anew.
func (c *checker) livesLost() {
	c.spel("lives", 1, 0)
	g := c.g
	g.q.blitz.LevelRights = 2
	for left := 2; left >= 0; left-- {
		g.q.unlockAt = 0
		g.answer((g.q.Choice + 1) % len(g.q.lesson.Choices))
		if g.q.blitz.Lives != left || g.q.blitz.LostAt != c.tr.now {
			c.wrongf("%d left, want %d", g.q.blitz.Lives, left)
		}
		if g.q.blitz.Level != 0 || g.q.blitz.LevelRights != 2 {
			c.wrongf("a wrong answer changes the level: %+v",
				g.q.blitz)
		}
		g.blitzNext()
		over := g.Screen == commons.ScreenGameOver
		if over != (left == 0) || g.q.blitz.Over != over {
			c.wrongf("%d left, over %v", left, over)
		}
	}
	g.startBlitz()
	b := g.q.blitz
	if b.Lives != 3 || b.Level != 0 || b.LevelRights != 0 || b.Over ||
		b.Difficulty != 0 || b.Quick != nil || b.Recent != nil ||
		b.Mixed != nil || b.Spacing.Held(g.q.lesson.Choices[0], 0) ||
		g.total != 0 || len(g.results) != 0 {
		c.wrongf("the next run begins with %+v", b)
	}
}

// leftTooLong: a question left too long takes a life and counts as wrong
// in the run, and is remembered as a miss: the log has it with nothing
// chosen, and it grades its card as a wrong answer does. One that stood
// open while the player was away is not remembered.
func (c *checker) leftTooLong() {
	c.spel("left too long", 1, 0)
	g := c.g
	g.streak = 2
	asked := g.q.lesson.Choices[g.q.Choice]
	g.timeOut(c.tr.now)
	b := &g.q.blitz
	if b.Lives != 2 || !g.q.answered || g.q.chosen != -1 ||
		g.total != 1 || g.streak != 0 ||
		!slices.Equal(g.results, []bool{false}) {
		c.wrongf("%+v, chosen %d of %d, %v", *b, g.q.chosen, g.total,
			g.results)
	}
	if !maps.Equal(b.Mixed, map[int]int{asked: 1}) ||
		b.Quick[asked] != 1 || !b.Spacing.Held(asked, 2) {
		c.wrongf("does not come back sooner: %+v", *b)
	}
	if log := c.logged(); strings.Count(log, "\n") != 1 ||
		!strings.Contains(log, `"chosen":-1,`) ||
		!strings.Contains(log, `"millis":0,`) {
		c.wrongf("the log has %q, want one line, nothing chosen", log)
	}
	missed := g.Cards.Cards[g.q.cardOf(asked).ID()]

	c.spel("wrong, to compare", 1, 0)
	g.q.unlockAt = 0
	g.answer((g.q.Choice + 1) % len(g.q.lesson.Choices))
	if c.logged() == "" {
		c.wrongf("is not saved")
	}
	card := g.q.cardOf(g.q.lesson.Choices[g.q.Choice])
	wrong := g.Cards.Cards[card.ID()]
	if wrong.Reps == 0 || missed.Reps != wrong.Reps ||
		missed.State != wrong.State || !missed.Due.Equal(wrong.Due) {
		c.wrongf("the card is %+v, and of one left too long %+v",
			wrong, missed)
	}

	c.spel("left too long while away", 1, 0)
	g.frameAt = c.tr.now
	c.tr.now = g.q.deadline() + 60
	g.Timeline.Clear() // it was heard before the player left
	g.comeBack()
	g.timeMovesOn(c.tr.now)
	if !g.q.answered || g.q.blitz.Lives != 2 {
		c.wrongf("answered %v, %d lives; want a life less",
			g.q.answered, g.q.blitz.Lives)
	}
	if c.logged() != "" || len(g.Cards.Cards) > 0 {
		c.wrongf("is remembered: %q, %d cards", c.logged(),
			len(g.Cards.Cards))
	}
}

// logged is the log of answers, "" when there is none.
func (c *checker) logged() string {
	data, _ := os.ReadFile(c.g.Cards.LogPath)
	return string(data)
}

// notTwiceInARow: from four intervals on, none is asked twice in a row;
// with fewer it may be.
func (c *checker) notTwiceInARow() {
	for level, want := range []bool{true, true, false, false} {
		c.spel("twice in a row", 1, level)
		twice := false
		c.g.newQuestion()
		for range 200 {
			was := c.g.q.Choice
			c.g.newQuestion()
			twice = twice || c.g.q.Choice == was
		}
		if twice != want {
			c.wrongf("level %d: %v, want %v", level+1, twice, want)
		}
	}
}
