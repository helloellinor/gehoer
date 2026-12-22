package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/voice"
	"math/rand"
	"sort"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Spel is the endless game: three lives, a clock on every question, and new
// intervals as the levels go up. A wrong answer or a question left too long
// takes a life; a new level gives one back. When the lives are gone the run
// is over, and the score is set against the record.

const (
	maxLives      = 3
	rightPerLevel = 6 // right answers from one level to the next, at most
	// right answers before ARTS may let a learnt level go sooner (Sak 243)
	leastPerLevel = 3
)

// headStartLevels: a run still starts at level 1, but the levels more
// than this many below the player's best pass after one right answer,
// quietly, so a returning player is soon where there is something to
// learn. Until 2026-12-18 every level asked 3 to 6 right answers in
// every run: a player at level 12 spent some 30 answers far above 85 %
// right, too easy to learn from (docs/learning-loop-research.md,
// recommendation 5). Everyone climbs the same ladder, so the records
// stay comparable. To go back, set it to a large number (99).
const headStartLevels = 3

// inHeadStart reports whether level (from 0) is part of a run's head
// start, for a player whose best level is best (from 1, 0 for none).
func inHeadStart(level, best int) bool {
	return level < best-1-headStartLevels
}

// blitzLadder is the order the intervals come in, one step per level, as in
// the interval program: two at level 1 and one more at each level after,
// so all twelve are in from level 11. Downwards and together come long
// before that (blitzStyle).
var blitzLadder = [][]int{
	{drill.Perf5, drill.Octave}, {drill.Maj3}, {drill.Perf4}, {drill.Min3}, {drill.Maj2}, {drill.Min2}, {drill.Tritone}, {drill.Maj6}, {drill.Min6}, {drill.Maj7}, {drill.Min7},
}

type blitz struct {
	levelAt  float64    // when the new level was said: the title flashes
	titleMid rl.Vector2 // the middle of the level's title, as last drawn
	lives    int
	level    int // from 0
	rights   int // right answers in this run
	// right answers on this level; the level pips show them
	levelRights int
	pending     bool
	news        []int   // the intervals the new level brings
	lostAt      float64 // when a life was last lost: its heart breaks
	timedOut    bool    // the question ran out of time
	over        bool
	fresh       []int // intervals the game brought for the first time in this run

	difficulty float64         // how hard the clock is: above 1 faster, below 1 slower
	quick      map[int]float64 // by interval: its own share of the clock, smaller each time it is got right (quickAfter)
	recent     []bool          // the last answers, right or not
	mixed      map[int]int     // how often each interval was part of a mix-up
	chased     bool            // the voice has said the record is close
	bass       bool            // stands in the bass clef (blitzBass)

	// by interval: its last answer in this run, for ARTS (drill)
	spacing drill.Spacing
}

// blitzChoices are the intervals of a level, in interval order.
func blitzChoices(level int) []int {
	var out []int
	for i := 0; i <= min(level, len(blitzLadder)-1); i++ {
		out = append(out, blitzLadder[i]...)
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

// blitzStyle is how the tones go at a level (from 0): upwards at the first,
// then every other downwards, then one in five together. From level 13,
// two levels after the last interval came, a third of each.
func blitzStyle(level, asked int) drill.Style {
	switch {
	case level > len(blitzLadder):
		return drill.Style(asked % 3)
	case level >= blitzTogetherFrom:
		// up, down, up, down, together
		return [...]drill.Style{drill.StyleUp, drill.StyleDown, drill.StyleUp, drill.StyleDown,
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
	blitzWideFrom = 1
	ledgerLow     = 26 // A3: two ledger lines under the treble staff
	ledgerHigh    = 42 // C6: two over it
)

// blitzRoots are the bottom tones a shape may stand on so that all of
// it stays within two ledger lines: the first, and how many.
func blitzRoots(sh drill.Shape, shift int) (first, span int) {
	top := 0
	for _, s := range sh.Steps {
		top = max(top, s)
	}
	return ledgerLow - shift, max(1, ledgerHigh-ledgerLow+1-top)
}

// blitzBass draws whether a question at a level stands in the bass
// clef.
func blitzBass(level int) bool {
	return level >= blitzBassFrom && rand.Intn(3) == 0
}

// timeLimit is how long a question may wait for its answer.
func (g *Game) timeLimit() float64 {
	diff := g.blitz.difficulty
	if diff == 0 {
		diff = 1
	}
	// each interval its own clock: one got right before must come faster
	f := 1.0
	if g.q.choice >= 0 && g.q.choice < len(g.lesson.Choices) {
		if q, ok := g.blitz.quick[g.lesson.Choices[g.q.choice]]; ok {
			f = q
		}
	}
	return max(quickLeast, (7-0.3*float64(g.blitz.level))/diff*f)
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

const (
	quickLeast = 2.0  // seconds: the shortest any clock runs, after the tones
	quickStep  = 0.78 // each right answer to an interval: 22 % less time for it
	quickFloor = 0.4  // never less than two fifths of the level's time (and never under quickLeast)
)

// pace is how long the waits between questions are, as a share of their
// length elsewhere: in the game they grow shorter level by level, 6 % a
// level, down to half from level 10 on.
func (g *Game) pace() float64 {
	if g.mode != modeBlitz {
		return 1
	}
	return max(0.5, 1-0.06*float64(g.blitz.level))
}

// startBlitz begins a new run of the game.
func (g *Game) startBlitz() {
	g.Voice.Hush()
	g.program, g.lessonNo = -1, 0
	g.mode = modeBlitz
	g.kind = drill.KindInterval
	g.blitz = blitz{lives: maxLives} // every run from level 1
	if g.Progress.BestLevel == 0 {
		// the very first run: the first two intervals are new
		g.Progress.BestLevel = 1
		g.blitz.fresh = blitzChoices(0)
	}
	g.setBlitzLevel()
	g.asked, g.right, g.total, g.streak = 0, 0, 0, 0
	g.results = nil
	g.startRun()
	g.Screen = commons.ScreenExercise
	g.newQuestion()
}

func (g *Game) setBlitzLevel() {
	g.lesson = drill.Lesson{Title: "Spel", Choices: blitzChoices(g.blitz.level), Style: drill.StyleUp}
	g.enabled = make([]bool, len(g.lesson.Choices))
	for i := range g.enabled {
		g.enabled[i] = true
	}
	g.buttons = g.choiceButtons()
}

// blitzRight counts a right answer, and goes up a level: after
// rightPerLevel right answers, or sooner, from leastPerLevel on, when ARTS
// has nothing left to bring back (drill.Spacing.Learnt). A level of the
// head start goes after one, and the next comes quietly.
func (g *Game) blitzRight(now float64) {
	b := &g.blitz
	b.rights++
	b.levelRights++
	warm := inHeadStart(b.level, g.Progress.BestLevel)
	if !warm && (b.levelRights < leastPerLevel ||
		(b.levelRights < rightPerLevel &&
			!b.spacing.Learnt(g.lesson.Choices))) {
		return
	}
	b.levelRights = 0
	b.level++
	b.pending = true
	b.news = nil
	if b.level < len(blitzLadder) {
		b.news = blitzLadder[b.level]
	}
	if b.lives < maxLives {
		b.lives++
	}
	if inHeadStart(b.level, g.Progress.BestLevel) {
		// still in the head start: the title swells, nothing is said
		b.levelAt = now
		buzz(hapticTick)
		return
	}
	_, cy := g.staffCentre()
	text := fmt.Sprintf("Nivå %d", b.level+1)
	// the new level flashes where the level stands, in the title, not on
	// the staff: as he says it, the title swells, blue, with sparks
	// «Nivå 3, no blir det spanande.»: the level and its words one sentence,
	// the words in the comma's pause
	g.speak("komma "+text, voice.Style{Color: look.Blue, OnTitle: true, Comma: true}, func() {
		t := look.Seconds()
		g.blitz.levelAt = t
		c := g.blitz.titleMid
		g.burst(c.X, c.Y, 24, []rl.Color{look.Blue, look.Star, look.Right, look.Wrong}, t)
		buzz(hapticHeavy)
	})
	// a few words for the new level, in Knallbra's mood
	g.speak("Nivå-ord", voice.Style{Color: look.Star, Size: 32, Down: -70,
		Level: 2})
	if b.level+1 > g.Progress.BestLevel {
		// further than ever: the new intervals join the collection
		g.Progress.BestLevel = b.level + 1
		g.Progress.Save()
		b.fresh = append(b.fresh, b.news...)
		for i, s := range b.news {
			text, y := "Nytt: "+drill.Shapes[drill.KindInterval][s].Name, cy-60+float32(i)*50
			g.speak(text, voice.Style{Color: look.Star, Size: 30, Down: y - cy})
			g.playNew(drill.Shapes[drill.KindInterval][s])
		}
	}
}

// playNew plays a new interval once its name is said, one tone after the
// other, upwards: the player hears what the new name sounds like. The voice
// waits while it rings, so the next line, and the next question, come after.
func (g *Game) playNew(sh drill.Shape) {
	g.speak(sh.Name, voice.Style{Mute: true, NoText: true}, func() {
		tones, _ := gamut.Spell(sh, gamut.MiddleC-g.shift())
		at := look.Seconds() + 0.15
		gap := toneGap[drill.KindInterval]
		for i, t := range tones {
			g.Player.Load(t.Midi)
			g.schedule = append(g.schedule,
				event{at: at + float64(i)*gap, midi: t.Midi})
		}
		g.Voice.Until = at + float64(len(tones)-1)*gap + ringTime
	})
}

// blitzWrong takes a life.
func (g *Game) blitzWrong(now float64) {
	b := &g.blitz
	b.lives--
	b.lostAt = now
	if b.lives <= 0 {
		buzz(hapticHeavy)
	}
}

// timeOut ends a question that waited too long: it counts as wrong, and the
// right shape is played once more.
func (g *Game) timeOut(now float64) {
	g.answered = true
	g.chosen = -1
	g.blitz.timedOut = true
	g.total++
	g.results = append(g.results, false)
	g.onWrong(g.streak, now, "Kjapp deg!") // too slow, not wrong
	g.streak = 0
	g.blitzWrong(now)
	g.tune(false, g.lesson.Choices[g.q.choice], -1)
	g.blitz.spacing.After(g.lesson.Choices[g.q.choice], false, 0, g.total)
	g.Player.Stop()
	g.schedule = g.schedule[:0]
	// on the last life too, before the end board:
	// the right one once more, after «Kjapp deg!», named as it plays, a word
	// to a tone
	at := now + max(0.4, g.Voice.Ahead()+0.1)
	g.queue(g.q.tones, at)
	g.Voice.CancelTimed()
	g.nameAsPlayed(g.shapeOf(g.q.choice).Name, g.q.tones, at, look.Right, false)
	// like a wrong answer, it waits for Neste
}

// blitzNext is next() for the game: the end of the run, or a new level's
// buttons before the next question.
func (g *Game) blitzNext() {
	b := &g.blitz
	g.Player.Stop()
	g.schedule = g.schedule[:0]
	if b.lives <= 0 {
		b.over = true
		g.endRun(commons.ScreenGameOver)
		return
	}
	if b.pending {
		b.pending = false
		g.setBlitzLevel()
	}
	g.newQuestion()
}

// deadline is when the current question runs out; 0 when it cannot.
func (g *Game) deadline() float64 {
	if g.mode != modeBlitz || g.answered {
		return 0
	}
	return g.unlockAt + g.timeLimit()
}
