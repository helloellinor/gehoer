package run

import (
	"math/rand"
	"sort"

	"gehoer/internal/drill"
)

// Spel is the endless game: three lives, a clock on every question, and new
// intervals as the levels go up. A wrong answer or a question left too long
// takes a life; a new level gives one back. When the lives are gone the run
// is over, and the score is set against the record.
//
// Its rules are here. What is said, shown and played for them is game's
// (blitz.go there).

const (
	// MaxLives is the lives a run begins with, and the most it can have.
	MaxLives = 3
	// PipsPerLevel is the balls to fill from one level to the next.
	PipsPerLevel = 6
	// quickPips is the balls a quick right answer fills (drill.Quick).
	quickPips = 2
)

// headStartLevels: a run still starts at level 1, but the levels more
// than this many below the player's best are filled by one right answer,
// quietly, so a returning player is soon where there is something to
// learn. Until 2026-12-18 every level asked 3 to 6 right answers in
// every run: a player at level 12 spent some 30 answers far above 85 %
// right, too easy to learn from (docs/learning-loop-research.md,
// recommendation 5). Everyone climbs the same ladder, so the records
// stay comparable. To go back, set it to a large number (99).
const headStartLevels = 3

// InHeadStart reports whether level (from 0) is part of a run's head
// start, for a player whose best level is best (from 1, 0 for none).
func InHeadStart(level, best int) bool {
	return level < best-1-headStartLevels
}

// BlitzLadder is the order the intervals come in, one step per level, as in
// the interval program: two at level 1 and one more at each level after,
// so all twelve are in from level 11. Downwards and together come long
// before that (BlitzStyle).
var BlitzLadder = [][]int{
	{drill.Perf5, drill.Octave}, {drill.Maj3}, {drill.Perf4}, {drill.Min3},
	{drill.Maj2}, {drill.Min2}, {drill.Tritone}, {drill.Maj6},
	{drill.Min6}, {drill.Maj7}, {drill.Min7},
}

// Blitz is a run of Spel. Begin it with its Lives; the rest is ready at
// zero.
type Blitz struct {
	LevelAt float64 // when the new level came: the title flashes
	Lives   int
	Level   int // from 0; the next one comes with its first question
	Rights  int // right answers in this run
	Pips    int // the balls filled on this level
	// Pending: the level is won, and the next question brings a new one
	Pending bool
	News    []int   // the intervals the next level brings, or brought
	LostAt  float64 // when a life was last lost: its heart breaks
	Over    bool
	// Fresh: intervals the game brought for the first time in this run
	Fresh []int

	// Difficulty is how hard the clock is: above 1 faster, below 1
	// slower; 0 before the first answer, as 1
	Difficulty float64
	// Quick, by interval: its own share of the clock, smaller each time
	// it is got right (quickAfter)
	Quick  map[int]float64
	Recent []bool      // the last answers, right or not
	Mixed  map[int]int // how often each interval was part of a mix-up
	Bass   bool        // stands in the bass clef (BlitzBass)

	// Spacing, by interval: its last answer in this run, for ARTS (drill)
	Spacing drill.Spacing

	Praise    QuickPraise // which quick answers are praised
	PraisedAt float64     // when one last was: its two balls shine
}

// BlitzChoices are the intervals of a level, in interval order.
func BlitzChoices(level int) []int {
	var out []int
	for i := 0; i <= min(level, len(BlitzLadder)-1); i++ {
		out = append(out, BlitzLadder[i]...)
	}
	sort.Ints(out)
	return out
}

// The game mixes early (Sak 176): one way only, in one clef, from the
// same bottom tone, was dull and too easy. Levels count from 0 here.
const (
	blitzDownFrom     = 1 // level 2: every other interval goes down
	blitzBassFrom     = 2 // level 3: the bass clef, a third of the time
	blitzTogetherFrom = 3 // level 4: one in five sounds together
)

// BlitzStyle is how the tones go at a level (from 0): upwards at the first,
// then every other downwards, then one in five together. From level 13,
// two levels after the last interval came, a third of each.
func BlitzStyle(level, asked int) drill.Style {
	switch {
	case level > len(BlitzLadder):
		return drill.Style(asked % 3)
	case level >= blitzTogetherFrom:
		// up, down, up, down, together
		return [...]drill.Style{drill.StyleUp, drill.StyleDown,
			drill.StyleUp, drill.StyleDown,
			drill.StyleTogether}[asked%5]
	case level >= blitzDownFrom:
		return drill.Style(asked % 2) // up, down
	}
	return drill.StyleUp
}

// From level 2 the tones of the game lie anywhere on the staff and up
// to two ledger lines under and over it: in the treble clef from A3 to
// C6, counted in letters (the bass clef lies gamut.BassShift lower).
const (
	// BlitzWideFrom is the first level, from 0, that BlitzRoots is for.
	BlitzWideFrom = 1

	ledgerLow  = 26 // A3: two ledger lines under the treble staff
	ledgerHigh = 42 // C6: two over it
)

// BlitzRoots are the bottom tones a shape may stand on so that all of
// it stays within two ledger lines: the first, and how many. shift is how
// far down the clef lies.
func BlitzRoots(sh drill.Shape, shift int) (first, span int) {
	top := 0
	for _, s := range sh.Steps {
		top = max(top, s)
	}
	return ledgerLow - shift, max(1, ledgerHigh-ledgerLow+1-top)
}

// BlitzBass draws whether a question at a level stands in the bass
// clef.
func BlitzBass(level int) bool {
	return level >= blitzBassFrom && rand.Intn(3) == 0
}

// The clock of a question, in seconds after its tones.
const (
	clockFirst = 7.0 // at level 1
	clockLess  = 0.3 // less for each level after
	quickLeast = 2.0 // the shortest any clock runs
)

// An interval's own share of the clock (quickAfter).
const (
	quickStep = 0.78 // each right answer to it: 22 % less time for it
	// never less than two fifths of the level's time (and never under
	// quickLeast)
	quickFloor = 0.4
)

// TimeLimit is how long a question of an interval may wait for its answer,
// in seconds.
func (b *Blitz) TimeLimit(interval int) float64 {
	difficulty := b.Difficulty
	if difficulty == 0 {
		difficulty = 1
	}
	// each interval its own clock: one got right before must come faster
	share := 1.0
	if q, ok := b.Quick[interval]; ok {
		share = q
	}
	return max(quickLeast,
		(clockFirst-clockLess*float64(b.Level))/difficulty*share)
}

// quickAfter is an interval's clock after an answer to it, as a share of
// the level's time: shorter by a step for each right answer, down to a
// floor; back to the whole time after a wrong one.
func quickAfter(f float64, right bool) float64 {
	if !right {
		return 1
	}
	if f == 0 {
		f = 1
	}
	return max(quickFloor, f*quickStep)
}

// The waits between questions (Pace).
const (
	paceStep  = 0.06 // shorter for each level, as a share
	paceFloor = 0.5  // from level 10 on
)

// Pace is how long the waits between questions are, as a share of their
// length elsewhere: they grow shorter level by level, 6 % a level, down to
// half from level 10 on.
func (b *Blitz) Pace() float64 {
	return max(paceFloor, 1-paceStep*float64(b.Level))
}

// Right counts a right answer, and reports whether it won the level: it
// fills one ball, a quick one quickPips, and on a level of the head start
// all of them. The full row wins, and what is over is dropped. A level won
// gives a life back.
//
// best is the player's best level (from 1).
func (b *Blitz) Right(quick bool, best int) (won bool) {
	b.Rights++
	switch {
	case InHeadStart(b.Level, best):
		b.Pips = PipsPerLevel
	case quick:
		b.Pips = min(b.Pips+quickPips, PipsPerLevel)
	default:
		b.Pips++
	}
	if b.Pips < PipsPerLevel {
		return false
	}
	b.Pending = true
	b.News = nil
	if next := b.Level + 1; next < len(BlitzLadder) {
		b.News = BlitzLadder[next]
	}
	if b.Lives < MaxLives {
		b.Lives++
	}
	return true
}

// NextLevel goes on to the level won, its row empty.
func (b *Blitz) NextLevel(now float64) {
	b.Level++
	b.Pips = 0
	b.Pending = false
	b.LevelAt = now
}

// Wrong takes a life, for a wrong answer or a question left too long.
func (b *Blitz) Wrong(now float64) {
	b.Lives--
	b.LostAt = now
}

// ---- the sweet spot: about 85 % right ----

// The clock follows how many of the last answers were right (Tune).
const (
	tuneAnswers = 16 // the answers looked at, the last ones
	tuneLeast   = 8  // fewer than this tell nothing

	tuneHigh   = 0.9  // more right than this: too easy
	tuneFaster = 0.06 // so much harder the clock then gets
	tuneMost   = 1.6  // but no harder than this

	tuneLow    = 0.78 // fewer right than this: too hard
	tuneSlower = 0.08 // so much easier the clock then gets
	tuneFewest = 0.6  // but no easier than this
)

// Tune moves the difficulty after an answer: above 90 % right the clock
// runs faster, below 78 % it gives more time. asked and chosen are
// intervals; chosen is -1 for a question left too long. A mix-up counts
// for both.
func (b *Blitz) Tune(right bool, asked, chosen int) {
	if b.Difficulty == 0 {
		b.Difficulty = 1
	}
	if b.Quick == nil {
		b.Quick = map[int]float64{}
	}
	b.Quick[asked] = quickAfter(b.Quick[asked], right)
	b.Recent = append(b.Recent, right)
	if len(b.Recent) > tuneAnswers {
		b.Recent = b.Recent[1:]
	}
	if !right {
		if b.Mixed == nil {
			b.Mixed = map[int]int{}
		}
		b.Mixed[asked]++
		if chosen >= 0 {
			b.Mixed[chosen]++
		}
	}
	if len(b.Recent) < tuneLeast {
		return
	}
	n := 0
	for _, r := range b.Recent {
		if r {
			n++
		}
	}
	share := float64(n) / float64(len(b.Recent))
	switch {
	case share > tuneHigh:
		b.Difficulty = min(tuneMost, b.Difficulty+tuneFaster)
	case share < tuneLow:
		b.Difficulty = max(tuneFewest, b.Difficulty-tuneSlower)
	}
}

// How much likelier an interval is to be asked (Pick), where one that is
// neither mixed up nor new weighs 1.
const (
	mixedWeight = 0.8 // more for each mix-up it was part of
	mixedMost   = 4   // counted up to so many
	newWeight   = 1.5 // more when the level brought it
)

// Pick picks what is asked next, from a pool of choice numbers: the
// highest ARTS priority first (drill.Spacing); else what is mixed up, and
// what just came in, more often, leaving out what is inside its enforced
// delay. choices are the intervals of the level, and answered how many
// answers the run has had.
func (b *Blitz) Pick(pool, choices []int, answered int) int {
	if c, ok := b.Spacing.Due(pool, choices, answered); ok {
		return c
	}
	var free []int
	for _, c := range pool {
		if !b.Spacing.Held(choices[c], answered) {
			free = append(free, c)
		}
	}
	if len(free) > 0 {
		pool = free
	}
	weights := make([]float64, len(pool))
	sum := 0.0
	news := map[int]bool{}
	for _, s := range b.News {
		news[s] = true
	}
	for i, c := range pool {
		s := choices[c]
		w := 1 + mixedWeight*float64(min(b.Mixed[s], mixedMost))
		if news[s] {
			w += newWeight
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
