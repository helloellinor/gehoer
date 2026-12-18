package game

import (
	"fmt"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"math"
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

// blitzLadder is the order the intervals come in, one step per level, as in
// the interval program. After all twelve, downwards and together follow.
var blitzLadder = [][]int{
	{drill.R5, drill.R8}, {drill.S3}, {drill.R4}, {drill.V3}, {drill.S2}, {drill.V2}, {drill.TT}, {drill.S6}, {drill.V6}, {drill.S7}, {drill.V7},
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

	diff     float64         // how hard the clock is: above 1 faster, below 1 slower
	quick    map[int]float64 // by interval: its own share of the clock, smaller each time it is got right (quickAfter)
	recent   []bool          // the last answers, right or not
	mixed    map[int]int     // how often each interval was part of a mix-up
	golden   bool            // this question is gold: double points
	lastGold bool
	chased   bool // the voice has said the record is close
	bass     bool // this question stands in the bass clef (blitzBass)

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

// blitzStyle is how the tones go at a level: upwards at the first, then
// every other downwards, then one in five together; with all twelve
// intervals in, a third of each.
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
// C6, counted as staffPos counts (the bass clef lies bassShift lower).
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
	diff := g.blitz.diff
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
	g.hush()
	g.program, g.lessonNo = -1, 0
	g.mode = modeBlitz
	g.kind = drill.KindInterval
	g.blitz = blitz{lives: maxLives} // every run from level 1
	if g.progress.BestLevel == 0 {
		// the very first run: the first two intervals are new
		g.progress.BestLevel = 1
		g.blitz.fresh = blitzChoices(0)
	}
	g.setBlitzLevel()
	g.asked, g.right, g.total, g.streak = 0, 0, 0, 0
	g.results = nil
	g.startRun()
	g.screen = screenExercise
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
// has nothing left to bring back (drill.Spacing.Learnt).
func (g *Game) blitzRight(now float64) {
	b := &g.blitz
	b.rights++
	b.levelRights++
	if b.levelRights < leastPerLevel || (b.levelRights < rightPerLevel &&
		!b.spacing.Learnt(g.lesson.Choices)) {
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
	_, cy := g.staffCentre()
	text := fmt.Sprintf("Nivå %d", b.level+1)
	// the new level flashes where the level stands, in the title, not on
	// the staff: as he says it, the title swells, blue, with sparks
	// «Nivå 3, no blir det spanande.»: the level and its words one sentence,
	// the words in the comma's pause
	g.speak("komma "+text, sayStyle{color: look.Blue, onTitle: true, comma: true}, func() {
		t := look.Seconds()
		g.blitz.levelAt = t
		c := g.blitz.titleMid
		g.burst(c.X, c.Y, 24, []rl.Color{look.Blue, look.Star, look.Right, look.Wrong}, t)
		buzz(hapticHeavy)
	})
	// a few words for the new level, in Knallbra's mood
	g.speak("Nivå-ord", sayStyle{color: look.Star, size: 32, down: -70,
		level: 2})
	if b.level+1 > g.progress.BestLevel {
		// further than ever: the new intervals join the collection
		g.progress.BestLevel = b.level + 1
		g.progress.Save()
		b.fresh = append(b.fresh, b.news...)
		for i, s := range b.news {
			text, y := "Nytt: "+drill.Shapes[drill.KindInterval][s].Name, cy-60+float32(i)*50
			g.speak(text, sayStyle{color: look.Star, size: 30, down: y - cy})
			g.playNew(drill.Shapes[drill.KindInterval][s])
		}
	}
}

// playNew plays a new interval once its name is said, one tone after the
// other, upwards: the player hears what the new name sounds like. The voice
// waits while it rings, so the next line, and the next question, come after.
func (g *Game) playNew(sh drill.Shape) {
	g.speak(sh.Name, sayStyle{mute: true, noText: true}, func() {
		tones, _ := tonesOf(sh, 28-g.shift())
		at := look.Seconds() + 0.15
		for i, t := range tones {
			g.Player.Load(t.midi)
			g.schedule = append(g.schedule, event{at: at + float64(i)*toneGap[drill.KindInterval], midi: t.midi})
		}
		g.voice.until = at + float64(len(tones)-1)*toneGap[drill.KindInterval] + ringTime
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
	if g.blitz.lives <= 0 {
		return // the game is over: nothing more to hear, the end board comes next
	}
	// the right one once more, after «Kjapp deg!», named as it plays, a word
	// to a tone
	at := now + max(0.4, g.voiceAhead()+0.1)
	g.queue(g.q.tones, at)
	g.cancelTimed()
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
		g.endRun(screenGameOver)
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

// timeLeft is the share of the clock left, and its colour: blue, then
// yellow, then a beating red.
func (g *Game) timeLeft(now float64) (float64, rl.Color) {
	left := 1.0
	switch {
	case g.answered:
		left = 0
		if !g.blitz.timedOut && g.chosen == g.q.choice {
			left = 1
		}
	case now > g.unlockAt:
		left = max(0, 1-(now-g.unlockAt)/g.timeLimit())
	}
	c := look.Blue // plenty of time: blue; then yellow; then a beating red
	switch {
	case left < 0.25:
		c = look.Wrong
		if !g.answered {
			// it beats in the last part
			c.A = uint8(170 + 85*math.Abs(math.Sin(now*14)))
		}
	case left < 0.5:
		c = look.Star
	}
	return left, c
}

// drawTimeBar shows the clock on the Mac, where there is no panel: as the
// bottom edge of the window itself, as on the phone it is the panel's.
func (g *Game) drawTimeBar(now float64) {
	if g.mode != modeBlitz {
		return
	}
	left, c := g.timeLeft(now)
	const h = 12
	rl.DrawRectangleRec(rl.NewRectangle(0, look.ScreenHeight-h, look.ScreenWidth, h), look.Shade(look.Background, 0.94))
	if left > 0 {
		rl.DrawRectangleRec(rl.NewRectangle(0, look.ScreenHeight-h, look.ScreenWidth*float32(left), h), c)
	}
}

// drawTimeBand shows the clock as the bottom edge of the answer panel.
func (g *Game) drawTimeBand(panel rl.Rectangle, c look.Corners, now float64) {
	if g.mode != modeBlitz {
		return
	}
	left, col := g.timeLeft(now)
	track := look.Shade(look.ButtonFill, 0.92)
	if effects.DrawBand(panel, c, 12, float32(left), track, col) {
		return
	}
	look.DrawBand(panel, c, 12, 1, track)
	look.DrawBand(panel, c, 12, float32(left), col)
}

// drawHearts draws the lives from (x, cy) to the right; the one just lost
// swells and fades.
func (g *Game) drawHearts(x, cy, r float32, now float64) float32 {
	b := g.blitz
	for i := 0; i < maxLives; i++ {
		hx := x + r + float32(i)*(2*r+10)
		switch {
		case i < b.lives:
			f := float32(1)
			if i == b.lives-1 && b.lives > 1 {
				f = swell(now-g.juice.gainAt, 0.06)
			}
			material.DrawSugarHeart(hx, cy, r*f, look.Wrong, true)
		case i == b.lives && now-b.lostAt < 0.5:
			// the lost one swells and fades over its empty glass
			material.DrawSugarHeart(hx, cy, r, look.Wrong, false)
			t := float32((now - b.lostAt) / 0.5)
			material.DrawSugar(hx, cy, r*(1+0.8*t), material.SugarKey{Colour: look.Wrong, Filled: true, Heart: true}, rl.NewColor(255, 255, 255, uint8(255*(1-t))))
		default:
			material.DrawSugarHeart(hx, cy, r, look.Wrong, false)
		}
	}
	return maxLives*(2*r+10) - 10
}

// heartsChipRect is the box for the lives in the phone's header, left of
// the score.
func (g *Game) heartsChipRect(score rl.Rectangle) rl.Rectangle {
	const r = 15
	w := float32(maxLives*(2*r+10)-10) + 2*18
	if look.Portrait() {
		// upright, beside the back button, away from the camera hole
		back := header(false).back.Rect
		return rl.NewRectangle(back.X+back.Width+look.Pad, score.Y, w, score.Height)
	}
	return rl.NewRectangle(score.X-look.Pad-w, score.Y, w, score.Height)
}

func (g *Game) drawHeartsChip(score rl.Rectangle, now float64) {
	r := g.heartsChipRect(score)
	material.DrawPuffy(r, look.Corners{look.Small, look.Small, look.Small, look.Small}, look.KeyFill, false)
	g.drawHearts(r.X+18, r.Y+r.Height/2, 15, now)
}

// gameOverButtons are the two ways on from the end of a run.
func gameOverButtons() (again, home control.Button) {
	w, h := float32(460), float32(78)
	if look.Touch {
		h = 110
	}
	y := look.ScreenHeight - look.Pad - (h + 16 + h*0.7)
	if look.Touch && look.Portrait() {
		y = look.ScreenHeight * 0.66
	}
	again = control.Button{Rect: rl.NewRectangle((look.ScreenWidth-w)/2, y, w, h), Label: "Ein gong til", Key: "return"}
	home = control.Button{Rect: rl.NewRectangle((look.ScreenWidth-w)/2, y+h+16, w, h*0.7), Label: "Heim", Key: "esc"}
	return
}

func (g *Game) drawGameOver() {
	b := &g.blitz
	again, home := gameOverButtons()
	lines := []string{"Ein gong til?"}
	if !g.juice.record {
		lines = []string{"Godt forsøk!", "Ein gong til?"}
	}
	g.drawBoard("", []boardStat{{fmt.Sprint(b.level + 1), "nivå"}, {fmt.Sprint(b.rights), "rette"}, {fmt.Sprint(g.board.bestRun), "lengste kombo"}},
		func(cx, y float32, now float64) { g.drawCollection(cx, y, 11, b.fresh, now) },
		lines, again.Rect.Y, func() { g.drawEndButtons(again, home, true) })
}

// updateGameOver starts a new run on the first key or tap.
func (g *Game) updateGameOver() {
	again, home := gameOverButtons()
	if look.Seconds()-g.board.at < boardGuard {
		return // not by a tap meant for the last question
	}
	switch {
	case escape() || control.Pressed(home):
		g.hush()
		g.screen = screenHome
	case enter() || keyHit(rl.KeySpace) || control.Pressed(again):
		g.startBlitz()
	}
}

// PreviewGame opens the game halfway into a run, with the clock half gone.
// PreviewStreak sets the run of right answers in a row: the combo.
func (g *Game) PreviewStreak(n int) { g.streak = n }
func (g *Game) PreviewGame() {
	g.startBlitz()
	g.blitz.level, g.blitz.rights, g.blitz.lives = 2, 14, 2
	g.setBlitzLevel()
	g.streak, g.juice.score, g.juice.shown = 3, 1240, 1240
	g.newQuestion()
	g.unlockAt = look.Seconds() - g.timeLimit()/2
	g.blitz.golden = true
}

// PreviewGameRight answers the question right.
func (g *Game) PreviewGameRight() {
	g.unlockAt = 0
	g.answer(g.q.choice)
}

// PreviewCombo opens the game with the combo at ×c: 2 bronze, 3
// silver, 4 gold.
func (g *Game) PreviewCombo(c int) {
	g.PreviewGame()
	g.streak = comboSteps[c-2]
}

// PreviewGameWrong answers the question wrong, with the nearest other choice.
func (g *Game) PreviewGameWrong() {
	g.unlockAt = 0
	wrong := (g.q.choice + 1) % len(g.lesson.Choices)
	for i := range g.lesson.Choices {
		if i != g.q.choice && g.enabled[i] {
			wrong = i
			break
		}
	}
	g.answer(wrong)
	g.flashWords("Høyr skilnaden", sayStyle{color: look.Ink, size: 32}, look.Seconds()-1) // as the flash stands, written out
	if g.compare != nil {
		for _, t := range g.q.tones {
			g.light(t.midi, look.Seconds()+5) // as the right one sounds in the comparison
		}
	}
}

// PreviewFallingWrong is a lesson's falling interval answered wrong:
// yours stands under the right one (Sak 178).
func (g *Game) PreviewFallingWrong() {
	g.PreviewLesson()
	g.style = drill.StyleDown
	g.askOn(g.q.choice, 24) // low: ledger lines by the heads (Sak 179)
	g.PreviewGameWrong()
}

// PreviewGameOver ends the run.
func (g *Game) PreviewGameOver() {
	g.blitz.lives = 0
	g.blitzNext()
	g.board.at -= 1.6
}

// PreviewRecord gives the preview a record and some points, for the home card.
func (g *Game) PreviewRecord() {
	g.progress.Scores["spel"], g.progress.XP = 1240, 1700
	g.progress.StreakDays, g.progress.StreakLast, g.progress.Freezes = 6, drill.Today(), 1
	g.progress.GoalDay, g.progress.GoalDone = drill.Today(), 13
	for _, sh := range []int{drill.R5, drill.R8, drill.S3, drill.R4, drill.V3} {
		// cards for gjentaking
		g.cards.Introduce(drill.Card{Kind: drill.KindInterval, Shape: sh})
	}
}

// PreviewLesson opens the lesson with the longest title, answered right.
func (g *Game) PreviewLesson() {
	g.startLesson(0, 8)
	g.unlockAt = 0
	g.answer(g.q.choice)
}

// levelTitle is how the level's title is drawn now: its size, larger for a
// moment as a new level is said, and its colour, blue then back to ink.
func (g *Game) levelTitle(size float32, ink rl.Color) (float32, rl.Color) {
	if g.mode != modeBlitz || g.blitz.levelAt == 0 {
		return size, ink
	}
	since := look.Seconds() - g.blitz.levelAt
	if since < 0 || since > 1.2 {
		return size, ink
	}
	// in Knallbra's mood: gold that beats once
	back := float32(math.Max(0, since-0.4) / 0.8)
	gold := look.Mix(moodInk(2, since, 0), ink, back)
	return size * swell(since, moodBeat(2)), gold
}

// PreviewFreeEdit opens free practice editing which answers are in it, one
// of them switched off.
func (g *Game) PreviewFreeEdit() {
	g.startLesson(-1, 0)
	g.editing = true
	for i := range g.enabled {
		if i != g.q.choice {
			g.toggle(i)
			break
		}
	}
}

// PreviewResult shows a finished lesson's result, passed, with points.
func (g *Game) PreviewResult() {
	g.startLesson(0, 1)
	g.right, g.total = 9, 10
	g.juice.score, g.juice.best = 820, 1100
	g.results = []bool{true, true, true, false, true, true, true, true, true, true}
	g.board.bestRun = 6
	g.endRun(screenResult)
	g.board.at -= 3
}

// PreviewGameOverShort ends the run a little short of the record.
func (g *Game) PreviewGameOverShort() {
	g.juice.record, g.juice.best = false, g.juice.score+150
}

// PreviewListen opens the first lesson for listening.
func (g *Game) PreviewListen() { g.startListen(0, 0) }

// PreviewInversion opens the first lesson of chords in inversion, answered
// right: the bonus asks for the root.
func (g *Game) PreviewInversion() {
	for p, pr := range g.programs {
		if pr.Kind != drill.KindChord {
			continue
		}
		for n, l := range pr.Lessons {
			if l.Inverted {
				g.startLesson(p, n)
				g.unlockAt = 0
				g.answer(g.q.choice)
				return
			}
		}
	}
}
