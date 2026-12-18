package game

import (
	"fmt"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/sound"
	"math"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The score of a run: every right answer gives points, more when it comes
// quickly, and all of it is multiplied by the combo, the number of right
// answers in a row. A wrong answer breaks the combo. Each lesson, free
// practice and repetition keep their own record.

const (
	basePoints = 10 // a right answer
	// a record is cheered only when the one beaten was at least this
	recordWorth = 200
	// extra for an answer at once, less until speedSeconds: quick is
	// worth five times slow
	speedPoints  = 40
	speedSeconds = 4.0 // after this, no speed points
	starPoints   = 40  // the hidden tone named in time
	slowPoints   = 10  // the hidden tone named, but late
	advanceRight = 0.5 // seconds a right answer shows before the next question
	advanceTone  = 1.2 // the same, after a wrong name of the hidden tone
)

// Haptic makes the phone give a short buzz. The Android build sets it.
var Haptic = func(kind int) {}

// buzzOff is the setting that keeps the phone still.
var buzzOff bool

func buzz(kind int) {
	if !buzzOff {
		Haptic(kind)
	}
}

const (
	hapticTick  = iota // a right answer
	hapticHeavy        // the combo grows, a star, a record
	hapticWrong        // a wrong answer
)

type popup struct {
	text  string
	x, y  float32
	at    float64
	size  float32
	color rl.Color
	big   bool    // grows in with an overshoot, and rises less; in the title font
	slot  bool    // in the flash spot: written from x, y is the top of its capitals
	hold  float64 // at least so long it stands: while he says it
	level int     // how strong: 2 beats once, 3 dances, 4 in all colours
	cut   float64 // when it was made to fade, with the notes it named (fadeFlashes); 0: not
}

type spark struct {
	x, y, vx, vy, r float32
	at              float64
	color           rl.Color
}

type juice struct {
	flashC      rl.Vector2 // the centre of the last flash, where its sparks fly from
	score       int
	shown       float32 // the score as drawn, rolling up to score
	best        int     // the record when the run began
	key         string  // where the record is kept
	xpStart     int     // the total points when the run began
	record      bool    // the record was beaten in this run
	gainAt      float64 // when points were last added: the score chip swells
	rightAt     float64 // when the last answer was right: its button swells
	shakeAt     float64 // when the last wrong answer came: the screen shakes
	joltAt      float64 // when a jackpot came: the picture jumps up
	gainLevel   int     // the luck of the points being gained: their mood
	chipLevel   int     // the mood of the last points, for the score chip
	comboSeen   int     // the combo when last drawn: to see it grow or break
	comboAt     float64 // when the combo last grew: its pill beats
	comboLostAt float64 // when a wrong answer broke it: the note goes red
	advanceAt   float64 // when to go on to the next question; 0 for never
	pops        []popup
	sparks      []spark
	fliers      []flier      // stars on their way to the bank
	popsAt      []laterSound // confetti still to come, its sound with it
	starLandAt  float64      // when the last one lands: the chip swells
	starWon     bool         // a star was won in this run: the gold frame round the piano is not needed
	known       map[int]int  // by shape: right in a row in this run, so its name need not be said each time
	electric    bool         // «Du er elektrisk!» has been said in this run
}

// combo is the multiplier now: it grows slowly with the right answers in
// a row, a step at each of comboSteps, and stops at ×5.
func (g *Game) combo() int { return comboOf(g.streak) }

// comboSteps are the runs at which the combo goes up a step.
var comboSteps = []int{3, 6, 10, 15}

// comboOf is the combo of a run of right answers in a row.
func comboOf(streak int) int {
	c := 1
	for _, s := range comboSteps {
		if streak >= s {
			c++
		}
	}
	return c
}

// scoreKey names the record of what is being played.
func (g *Game) scoreKey() string {
	switch {
	case g.mode == modeBlitz:
		return "spel"
	case g.mode == modeReview:
		return "repetisjon"
	case g.program < 0:
		return "fri"
	}
	return drill.LessonKey(g.programs[g.program].ID, g.lessonNo)
}

// startRun clears the score for a new lesson or session.
func (g *Game) startRun() {
	key := g.scoreKey()
	g.juice = juice{key: key, best: g.progress.Scores[key], xpStart: g.progress.XP}
	g.board = board{}
}

// gain adds points, shows them rising from (x, y), and keeps the record.
func (g *Game) gain(points int, x, y float32, now float64) {
	if line, onStart := g.gainQuiet(points, x, y, now); line != "" {
		st := sayStyle{color: look.Star, size: 40, down: 70}
		if line == "Ny rekord!" {
			// Jackpot's mood: every colour, and the picture jumps
			st.size, st.level = 56, 4
			was := onStart
			onStart = func() {
				g.juice.joltAt = look.Seconds()
				if was != nil {
					was()
				}
			}
		}
		g.speak(line, st, onStart)
	}
}

// recordSparks are the sparks and the buzz of a new record, as it is said.
func (g *Game) recordSparks() {
	t := look.Seconds()
	c := g.juice.flashC
	g.burst(c.X, c.Y, 24, []rl.Color{look.Star, look.Shade(look.Star, 1.25)}, t)
	buzz(hapticHeavy)
}

// gainQuiet adds points as gain does, but leaves it to the caller to say
// what is to be said of them: «Ny rekord!» or «Rekordjakt», or "".
func (g *Game) gainQuiet(points int, x, y float32, now float64) (line string, onStart func()) {
	j := &g.juice
	j.score += points
	j.gainAt = now
	g.progress.XP += points
	// the points rise in the mood of their luck (set by onRight)
	lv := j.gainLevel
	j.chipLevel = lv // and the score chip beats in it
	j.pops = append(j.pops, popup{text: fmt.Sprintf("+%d", points),
		x: x, y: y, at: now, size: moodSize(lv),
		color: moodInk(lv, 0, 0), level: lv})
	if j.score > j.best && j.best > 0 && !j.record {
		j.record = true
		// said only in the game, and only over a record worth the name: in
		// a lesson, or over a short first try, one answer would break it
		if g.mode == modeBlitz && j.best >= recordWorth {
			line, onStart = "Ny rekord!", g.recordSparks
		}
	}
	if !j.record && j.best > 0 && g.mode == modeBlitz && !g.blitz.chased && j.score*100 >= j.best*85 {
		g.blitz.chased = true
		line, onStart = "Rekordjakt", nil
	}
	if !g.progress.RecordScore(j.key, j.score) {
		g.progress.Save()
	}
	return
}

// onRight scores a right answer given with the button of the given choice.
func (g *Game) onRight(choice int, now float64) {
	j := &g.juice
	x, y := g.buttonCentre(choice)
	top := y
	if choice >= 0 && choice < len(g.buttons) {
		top = g.buttons[choice].Rect.Y
	}
	thinking := max(0, now-g.unlockAt)
	speed := int(speedPoints * max(0, 1-thinking/speedSeconds))
	if g.mode == modeLesson {
		// a lesson is for learning: there a right answer thought over is
		// worth more, not a quick one; quietly, only in the points
		speed = int(speedPoints * min(1, thinking/speedSeconds))
	}
	points := (basePoints + speed) * g.combo()
	if g.blitz.golden {
		points *= 2 // gold: double
	}
	// now and then, out of the blue, a right answer is worth more; not
	// before a few are got right in the run, so it feels earned, not given
	times, luck := 1, ""
	if g.right >= surpriseFrom {
		times, luck = surprise(rand.Float64())
	}
	points *= times
	j.gainLevel = luckLevel(luck)
	record, recordStart := g.gainQuiet(points, x, top-8, now)
	j.gainLevel = 0 // other points (a bonus, a star) are plain
	j.rightAt = now
	g.burst(x, y, 12, []rl.Color{look.Right, look.Shade(look.Right, 1.35)}, now)
	// the rhyme of the interval heard, said before its name (nynorsk and
	// bokmål only: in English it does not rhyme)
	shape := g.lesson.Choices[g.q.choice]
	if j.known == nil {
		j.known = map[int]int{}
	}
	rhyme := ""
	if g.kind == drill.KindInterval && g.tongue != localization.English {
		rhyme = rhymes[g.shapeOf(g.q.choice).Name]
	}
	// one thing said before the name, with a comma, never two or three in
	// a row: a new record, else luck, gold, the rhyme, the chase of the
	// record, else the praise of a run (only its milestones have a word)
	lead, style, onStart := "", sayStyle{color: look.Star, size: 40, down: -60, comma: true}, func() {}
	switch {
	case record == "Ny rekord!":
		// in Jackpot's mood: every colour, and the picture jumps
		lead, style.size, style.down, style.level = record, 56, 0, 4
		onStart = func() {
			g.juice.joltAt = look.Seconds()
			recordStart()
		}
	case luck == "Jackpot!":
		// ×10: the biggest, in every colour, and the picture jumps
		lead, style.size, style.down, style.level = luck, 66, 0, 4
		onStart = func() {
			g.juice.joltAt = look.Seconds()
			c := g.juice.flashC
			g.burstWith(c.X, c.Y, 60, []rl.Color{look.Star, look.Shade(look.Star, 1.3), look.Right, look.Blue, look.Wrong}, look.Seconds(), g.twinkle)
			g.burst(c.X, c.Y, 40, []rl.Color{look.Star, look.Shade(look.Star, 0.8)}, look.Seconds()+0.25)
			buzz(hapticHeavy)
		}
	case g.combo() == 4 && comboOf(g.streak-1) < 4:
		// the combo has just reached gold: the box turns to gold now
		lead, onStart = "Gull!", func() {
			g.burst(x, y, 24, []rl.Color{look.Star, look.Shade(look.Star, 1.3), look.Shade(look.Star, 0.8)}, look.Seconds())
			buzz(hapticHeavy)
		}
	case g.struggledWith(shape):
		// right at last on one usually got wrong (counted before
		// this answer, which record() adds after)
		lead, style.color, style.size, style.down = "Endeleg!",
			look.Right, 54, 0
		onStart = func() {
			c := g.juice.flashC
			cs := []rl.Color{look.Right, look.Shade(look.Right, 1.35),
				look.Star}
			g.burst(c.X, c.Y, 28, cs, look.Seconds())
			buzz(hapticHeavy)
		}
	case g.gradeUp(shape) >= 2:
		// this answer lifts the shape's grade
		lead = fmt.Sprintf("No fekk du ein %d-ar!", g.gradeUp(shape))
		style.color, style.size, style.down = look.Right, 48, 0
		onStart = func() {
			c := g.juice.flashC
			cs := []rl.Color{look.Right, look.Shade(look.Right, 1.35)}
			g.burst(c.X, c.Y, 20, cs, look.Seconds())
			buzz(hapticHeavy)
		}
	case electric(g.streak, thinking) && !j.electric:
		// rare: a long run, answered in a flash; once a run
		j.electric = true
		lead, style.color, style.size, style.down = "Du er elektrisk!", look.Blue, 52, 0
		onStart = func() {
			c := g.juice.flashC
			g.burst(c.X, c.Y, 36, []rl.Color{look.Blue, look.Shade(look.Blue, 1.4), look.Star}, look.Seconds())
			buzz(hapticHeavy)
		}
	case luck == "Rått!":
		// ×5: blue and gold, a big cloud of sparks, the letters dance
		lead, style.color, style.size, style.down = luck, look.Blue, 60, 0
		style.level = 3
		onStart = func() {
			c := g.juice.flashC
			cs := []rl.Color{look.Blue, look.Shade(look.Blue, 1.4), look.Star,
				look.Shade(look.Star, 1.3)}
			g.burst(c.X, c.Y, 44, cs, look.Seconds())
			buzz(hapticHeavy)
		}
	case luck == "Knallbra!":
		// ×3: gold that beats once, sparks
		lead, style.size, style.down, style.level = luck, 54, 0, 2
		onStart = func() {
			c := g.juice.flashC
			cs := []rl.Color{look.Star, look.Shade(look.Star, 1.3), look.Right}
			g.burst(c.X, c.Y, 28, cs, look.Seconds())
			buzz(hapticHeavy)
		}
	case luck == "Flott!":
		// ×2: a bigger gold word, a few sparks
		lead, style.size, style.down, style.level = luck, 48, 0, 1
		onStart = func() {
			c := g.juice.flashC
			cs := []rl.Color{look.Star, look.Shade(look.Star, 1.3)}
			g.burst(c.X, c.Y, 10, cs, look.Seconds())
		}
	case rhyme != "" && (shape == drill.R5 || j.known[shape] < 2):
		// ×1: a word rhyming with the name, when the name is said:
		// «Fint, rein kvint.» always, the others while still new
		lead = rhyme
		style.color, style.size = look.Right, 40
		if g.streak >= 2 && praise(g.streak) != "" {
			// a milestone of the run keeps its sparks
			style.size, style.down = 52, 0
			green := []rl.Color{look.Right, look.Shade(look.Right, 1.35)}
			onStart = func() {
				c := g.juice.flashC
				g.burst(c.X, c.Y, 16, green, look.Seconds())
				buzz(hapticHeavy)
			}
		}
	case record == "Rekordjakt":
		lead = record
	case g.streak >= 2 && praise(g.streak) != "":
		lead, style.color, style.size, style.down = praise(g.streak), look.Right, 52, 0
		onStart = func() {
			c := g.juice.flashC
			g.burst(c.X, c.Y, 16, []rl.Color{look.Right, look.Shade(look.Right, 1.35)}, look.Seconds())
			buzz(hapticHeavy)
		}
	}
	// a shape is named the first two times it is got right in a row; from
	// the third on, not, which saves time once it is known. Named again
	// after a miss, and whenever praise leads in, whose comma waits for the
	// name ("Fint, rein kvint." so always)
	j.known[shape]++
	named := lead != "" || j.known[shape] <= 2
	switch {
	case lead != "" && lead == rhyme:
		// «Ny pers, stor ters.»: said as one sentence with the name
		g.speak("rim "+g.shapeOf(g.q.choice).Name, style, onStart)
	case lead != "":
		g.speak("komma "+lead, style, onStart) // «Bra, rein kvint.»
	}
	buzz(hapticTick)
	// the praise came at once (above); then the name of what you heard,
	// and with the name the interval's two tones sound together
	if g.circle() {
		// the key named as its tonic chord sounds
		g.nameCircle(max(now+g.voiceAhead(), now+0.15), look.Right)
		named = false
	} else if g.kind == drill.KindDegree {
		// no name said whole: the tone goes home to the tonic, each step
		// named as it sounds
		g.resolveDegree(g.q.tones[1], max(now+g.voiceAhead(), now+0.15), look.Right)
		named = false
	}
	if g.kind == drill.KindInterval {
		at := max(now+g.voiceAhead(), now+0.15)
		for _, t := range g.q.tones {
			g.player.Load(t.midi)
			g.schedule = append(g.schedule, event{at: at, midi: t.midi})
		}
	}
	if named {
		g.speak(g.shapeOf(g.q.choice).Name, sayStyle{color: look.Right, size: 40, down: 60})
	}
	if g.mode == modeBlitz {
		g.blitzRight(now)
	}
	if g.kind != drill.KindInterval {
		j.advanceAt = now + advanceRight*g.pace()
	}
}

// lastLife reports whether a wrong answer now ends the game: the run has
// one life left, about to be lost.
func (g *Game) lastLife() bool { return g.mode == modeBlitz && g.blitz.lives <= 1 }

// onWrong breaks the combo with a shake; word is what he says at once.
func (g *Game) onWrong(lost int, now float64, word string) {
	j := &g.juice
	if j.known != nil && g.q.choice >= 0 && g.q.choice < len(g.lesson.Choices) {
		j.known[g.lesson.Choices[g.q.choice]] = 0 // missed: named again until it is known again
	}
	j.shakeAt = now
	j.advanceAt = 0
	// a dry knock at once, and he says it with it, short and hard, as the
	// word flashes: whatever he was saying is cut off for it
	g.hush()
	g.click.Play()
	g.speak(word, sayStyle{color: look.Wrong, size: 56, down: -50})
	if g.lastLife() {
		// the game is over: no lesson in it, the end board comes next
		buzz(hapticWrong)
		return
	}
	if lost >= 2 {
		// he says so, and the words come as he does
		g.speak("Kombo broten", sayStyle{color: look.Muted, size: 34})
	}
	if g.chosen >= 0 && g.lesson.Written() {
		// nothing to hear: he names what it was, as the staff shows it
		g.speak(g.shapeOf(g.q.choice).Name, sayStyle{color: look.Right, size: 40, down: 60})
	} else if g.chosen >= 0 && !g.progress.CompareOff {
		g.speak("Høyr skilnaden", sayStyle{color: look.Ink, size: 32, down: 60}) // and then the difference is played
	}
	buzz(hapticWrong)
}

// flashWords shows words on the stave for a moment: the written feedback,
// as a flash and not a line that stays. It is called as the voice says
// them (see speak). Long words are made smaller to fit; away from the
// stave, they flash in the middle of what is shown.
func (g *Game) flashWords(text string, st sayStyle, at float64) {
	// elsewhere: in the middle, a little below
	var cx, cy float32 = look.ScreenWidth / 2, look.ScreenHeight * 0.62
	switch g.screen {
	case screenExercise:
		// always the same spot by the staff, written from its left edge
		x, y, w := g.flashSpot()
		size := st.size
		for size > 16 && g.widthIn(g.titleFont, text, size) > w {
			size--
		}
		g.setFlash(popup{text: text, x: x, y: y, at: at, size: size, color: st.color, big: true, slot: true},
			rl.NewVector2(x+g.widthIn(g.titleFont, text, size)/2, y+g.capHeight(g.titleFont, size)/2))
		g.juice.pops[len(g.juice.pops)-1].level = st.level
		return
	case screenGameOver, screenReviewDone, screenResult:
		// one spot, centred like the rest of the screen: in the middle of the
		// room between the rank panel and the buttons; a new flash takes it
		// from the one before
		size := st.size
		for size > 16 && g.widthIn(g.titleFont, text, size) > look.ScreenWidth-2*look.Pad {
			size--
		}
		w := g.widthIn(g.titleFont, text, size)
		x := look.ScreenWidth/2 - w/2 + g.inkLeft(g.titleFont, text, size)
		y := g.board.mid - g.capHeight(g.titleFont, size)/2
		g.setFlash(popup{text: text, x: x, y: y, at: at, size: size, color: st.color, big: true, slot: true},
			rl.NewVector2(look.ScreenWidth/2, g.board.mid))
		return
	}
	g.juice.pops = append(g.juice.pops, popup{text: text, x: cx, y: cy + st.down, at: at, size: st.size, color: st.color, big: true})
	g.juice.flashC = rl.NewVector2(cx, cy+st.down)
	g.juice.pops[len(g.juice.pops)-1].level = st.level
}

// holdFlash keeps the flash just written standing at least d seconds: as
// long as the voice takes to say it, so it can be read along to the end.
// flashFits reports whether text stands in the flash spot without being
// made much smaller than asked (flashWords shrinks it to fit).
func (g *Game) flashFits(text string, size float32) bool {
	w := look.ScreenWidth - 2*look.Pad
	if g.screen == screenExercise {
		_, _, w = g.flashSpot()
	}
	return g.widthIn(g.titleFont, text, size*0.8) <= w
}

func (g *Game) holdFlash(d float64) {
	if n := len(g.juice.pops); n > 0 && g.juice.pops[n-1].big {
		g.juice.pops[n-1].hold = d
	}
}

// setFlash puts p in the flash spot, in place of the flash before it, and
// keeps its centre for the sparks that go with it.
func (g *Game) setFlash(p popup, centre rl.Vector2) {
	keep := g.juice.pops[:0]
	for _, q := range g.juice.pops {
		if !q.slot {
			keep = append(keep, q)
		}
	}
	g.juice.pops = append(keep, p)
	g.juice.flashC = centre
}

// flashSpot is where the flashes are written: the left edge of the staff
// and where the capitals begin, at the top of the room over the staff; and
// how wide a flash may be.
func (g *Game) flashSpot() (x, y, w float32) {
	if !look.Touch {
		// on the Mac, as on the phone lying down, in the staff's own room
		// over its lines: the piano is under it
		st := g.macStaff()
		r := nudged("blinkord", rl.NewRectangle(st.X, st.Y, st.Width, g.capHeight(g.titleFont, 56)))
		return r.X, r.Y, r.Width
	}
	s := g.phone().staff
	zoom := s.Height / (staffBlockBottom - staffBlockTop)
	w = (g.staffWidth() + g.phone().staffSnap) * zoom
	return s.X + s.Width/2 - w/2, s.Y, w
}

// sayToneName is whether he says the hidden tone's name when the bonus
// round ends. Off since 2026-12-07: said as the next question comes, the
// name seemed to belong to that one. Kept for later.
const sayToneName = false

// onBonus scores the hidden tone's name and goes on after a moment.
func (g *Game) onBonus(state int, now float64) {
	j := &g.juice
	x, y := g.starCentre()
	// the name of the hidden tone flashes and is said: green when you had it,
	// red when you did not
	nameColor := look.Right
	if state == bonusWrong || state == bonusSkipped {
		nameColor = look.Wrong
	}
	// its name is written on its key, not on the staff, as he says it; or
	// at once, while he does not say it
	if sayToneName {
		g.speak(g.bonus.names[0], sayStyle{color: nameColor, size: 44, onKey: true}, func() { g.bonus.namedAt = look.Seconds() })
	} else {
		g.bonus.namedAt = now
	}
	switch state {
	case bonusWon:
		g.gain(starPoints*g.combo(), x, y+40, now)
		// the star flies from the note up to the stars, the bank
		from := rl.NewVector2(g.bandCanvas.X+g.bandCanvas.Width/2, g.bandCanvas.Y+30)
		j.fliers = append(j.fliers, flier{from: from, to: rl.NewVector2(x, y), at: now})
		j.starLandAt = now + flightTime
		// at once, on the key: the glass rings and the star takes off; it
		// lands in the bank with a spray of its own, quietly
		g.burstWith(from.X, from.Y, 14, []rl.Color{look.Star, look.Shade(look.Star, 1.3)}, now, g.twinkle)
		g.burstWith(x, y, 10, []rl.Color{look.Star, look.Shade(look.Star, 1.3)}, now+flightTime, nil)
		buzz(hapticHeavy)
		// he says so only when he has nothing else to say: after praise it
		// would come long after the star
		if !g.voiceBusy(now) {
			g.speak("Stjerne!", sayStyle{color: look.Star, size: 36, down: -60})
		}
	case bonusSlow:
		g.gain(slowPoints*g.combo(), x, y+40, now)
	}
	j.advanceAt = now + advanceRight*g.pace()
	if state == bonusWrong {
		j.advanceAt = now + advanceTone*g.pace()
	}
}

// flier is a won star on its way from the note to the stars.
type flier struct {
	from, to rl.Vector2
	at       float64
}

// flightTime is how long a star takes to fly to the bank.
const flightTime = 0.7

// drawFliers draws the stars in flight: up in an arc, larger in the middle,
// gone when they land. They come into the bank from below, never down from
// above, where they would fall behind the title (the user, 2026-12-08).
func (g *Game) drawFliers(now float64) {
	j := &g.juice
	keep := j.fliers[:0]
	for _, f := range j.fliers {
		t := float32((now - f.at) / flightTime)
		if t >= 1 {
			continue
		}
		keep = append(keep, f)
		if t < 0 {
			continue
		}
		e := 1 - (1-t)*(1-t) // fast off, soft landing
		// a curve bent under the bank: off on a slant, in straight from below
		cx, cy := f.to.X, (f.from.Y+f.to.Y)/2
		x := (1-e)*(1-e)*f.from.X + 2*(1-e)*e*cx + e*e*f.to.X
		y := (1-e)*(1-e)*f.from.Y + 2*(1-e)*e*cy + e*e*f.to.Y
		r := 16 + 14*float32(math.Sin(float64(t)*math.Pi))
		material.DrawSugarStar(x, y, r, true)
	}
	j.fliers = keep
}

// praise is the word for a combo milestone, or "" between them.
func praise(streak int) string {
	switch {
	case streak == 2:
		return "Bra!"
	case streak == 3:
		return "Sånn, ja!"
	case streak == 5:
		return "Strålande!"
	case streak == 7:
		return "Fantastisk!"
	case streak >= 10 && streak%5 == 0:
		return "Utruleg!"
	}
	return ""
}

// surprise is the luck of a right answer, r drawn from 0 to 1: mostly
// nothing, now and then three times the points, very seldom ten. Not
// knowing when is what keeps one playing.
func surprise(r float64) (times int, word string) {
	for _, l := range luckLevels {
		if r < l.chance {
			return l.times, l.word
		}
		r -= l.chance
	}
	return 1, ""
}

// luckLevels are the steps of luck, biggest first: the more points, the
// stronger the word, and the more the flash does (level, see drawJuice)
var luckLevels = []struct {
	times  int
	word   string
	chance float64
}{
	{10, "Jackpot!", jackpotChance},
	{5, "Rått!", fiveChance},
	{3, "Knallbra!", tripleChance},
	{2, "Flott!", doubleChance},
}

const (
	surpriseFrom  = 3     // right answers in a run before luck may strike
	jackpotChance = 0.01  // one right answer in a hundred
	fiveChance    = 0.02  // one in fifty
	tripleChance  = 0.05  // one in twenty
	doubleChance  = 0.125 // one in eight
)

// luckLevel is the level of a word of luck: 1 Flott, 2 Knallbra, 3 Rått,
// 4 Jackpot; 0 for none.
func luckLevel(word string) int {
	for i, l := range luckLevels {
		if l.word == word {
			return len(luckLevels) - i
		}
	}
	return 0
}

// The moods of the levels, the same wherever they show: Flott a calm
// gold that swells softly; Knallbra gold that beats once; Rått blue that
// dances; Jackpot every colour, and the picture jumps.

// moodInk is the colour of a level's mood at t seconds, for the i-th
// letter or digit: Jackpot runs through the colours of the game.
func moodInk(level int, t float64, i int) rl.Color {
	switch {
	case level >= 4:
		rainbow := []rl.Color{look.Star, look.Right, look.Blue, look.Wrong}
		return rainbow[(int(t*8)+i)%len(rainbow)]
	case level == 3:
		return look.Blue
	}
	return look.Star
}

// moodBeat is how much a level's mood swells (see swell).
func moodBeat(level int) float32 {
	return []float32{0.14, 0.18, 0.28, 0.3, 0.4}[min(level, 4)]
}

// moodSize is the size of the points risen from a right answer.
func moodSize(level int) float32 {
	return []float32{30, 36, 42, 50, 60}[min(level, 4)]
}

// rhymes are said before an interval's name, rhyming with it: «Fint,
// rein kvint.» Only in nynorsk and bokmål.
var rhymes = map[string]string{
	"rein kvart":  "Du er smart",
	"tritonus":    "Bonus",
	"vesle sekst": "Dine evner veks",
	"stor sekst":  "Perfekt",
	"rein kvint":  "Fint",
	"stor septim": "Sublim",
}

// electric reports whether a right answer earns «Du er elektrisk!»: the
// eighth right in a row or later, given within 1.2 seconds of the tones.
func electric(streak int, thinking float64) bool {
	return streak >= 8 && thinking < 1.2
}

// burst throws n sparks out from (x, y).
func (g *Game) burst(x, y float32, n int, colors []rl.Color, at float64) {
	g.burstWith(x, y, n, colors, at, g.pop)
}

// laterSound is a sound to be played when the confetti it goes with comes.
type laterSound struct {
	at   float64
	clip *sound.Clip
}

// burstWith is burst with its own sound in place of the pop.
func (g *Game) burstWith(x, y float32, n int, colors []rl.Color, at float64, clip *sound.Clip) {
	// confetti sounds as it flies: now, or when it comes; nil: quietly
	switch {
	case clip == nil:
	case at <= look.Seconds()+0.01:
		clip.Play()
	default:
		g.juice.popsAt = append(g.juice.popsAt, laterSound{at, clip})
	}
	for i := 0; i < n; i++ {
		a := rand.Float64() * 2 * math.Pi
		v := 200 + rand.Float32()*300
		g.juice.sparks = append(g.juice.sparks, spark{
			x: x, y: y,
			vx: v * float32(math.Cos(a)), vy: v*float32(math.Sin(a)) - 260,
			r: 3 + rand.Float32()*3, at: at,
			color: colors[rand.Intn(len(colors))],
		})
	}
}

// buttonCentre is the middle of an answer button.
func (g *Game) buttonCentre(choice int) (float32, float32) {
	if choice < 0 || choice >= len(g.buttons) {
		return look.ScreenWidth / 2, look.ScreenHeight / 2
	}
	r := g.buttons[choice].Rect
	return r.X + r.Width/2, r.Y + r.Height/2
}

// staffCentre is the middle of the staff, where the combo is shown.
func (g *Game) staffCentre() (float32, float32) {
	if look.Touch {
		s := g.phone().staff
		return s.X + s.Width/2, s.Y + s.Height/2
	}
	st := g.macStaff()
	return st.X + st.Width/2, st.Y + st.Height/2
}

// starCentre is where the stars are counted.
func (g *Game) starCentre() (float32, float32) {
	if look.Touch {
		r := g.starChipRect(header(g.mode == modeFree).stars)
		return r.X + r.Width/2, r.Y + r.Height/2
	}
	return macStarPos.X, macStarPos.Y
}

// swell is how much larger something is drawn a moment after it happened:
// up quickly, then back with a little spring.
func swell(since float64, amount float32) float32 {
	const length = 0.35
	if since < 0 || since > length {
		return 1
	}
	t := float32(since / length)
	return 1 + amount*float32(math.Sin(float64(t)*math.Pi))*(1-t*0.5)
}

// grow scales a rectangle about its middle.
func grow(r rl.Rectangle, f float32) rl.Rectangle {
	w, h := r.Width*f, r.Height*f
	return rl.NewRectangle(r.X-(w-r.Width)/2, r.Y-(h-r.Height)/2, w, h)
}

// shakeOffset moves the whole picture for a moment after a wrong answer.
func (g *Game) shakeOffset(now float64) rl.Vector2 {
	const length = 0.4
	since := now - g.juice.shakeAt
	if g.screen != screenExercise || g.juice.shakeAt == 0 || since > length {
		return rl.Vector2{}
	}
	f := float32(1 - since/length)
	return rl.NewVector2(6*f*float32(math.Sin(since*60)), 0)
}

// joltOffset lifts the whole picture for a moment after a jackpot: a
// jump up and back, not the side to side of a wrong answer.
func (g *Game) joltOffset(now float64) rl.Vector2 {
	const length = 0.45
	since := now - g.juice.joltAt
	if g.screen != screenExercise || g.juice.joltAt == 0 || since > length {
		return rl.Vector2{}
	}
	t := since / length
	lift := 14 * math.Sin(t*math.Pi*3) * (1 - t)
	return rl.NewVector2(0, -float32(lift))
}

// drawJuice draws the sparks and the rising texts over everything else.
func (g *Game) drawJuice(now float64) {
	j := &g.juice
	defer g.drawFliers(now) // over everything
	waiting := j.popsAt[:0]
	for _, l := range j.popsAt {
		if l.at <= now {
			l.clip.Play()
		} else {
			waiting = append(waiting, l)
		}
	}
	j.popsAt = waiting
	const sparkLife, gravity = 0.75, 1400
	live := j.sparks[:0]
	for _, s := range j.sparks {
		t := float32(now - s.at)
		if t > sparkLife {
			continue
		}
		live = append(live, s)
		if t < 0 {
			continue
		}
		x, y := s.x+s.vx*t, s.y+s.vy*t+gravity*t*t/2
		c := s.color
		c.A = uint8(255 * (1 - t/sparkLife))
		effects.AddSpark(x, y, s.r*(1-t/sparkLife*0.5), c)
	}
	j.sparks = live
	effects.DrawSparks()

	keep := j.pops[:0]
	for _, p := range j.pops {
		life := 0.9
		runes := []rune(p.text)
		if p.big {
			// written out letter by letter, then held a moment
			life = 1.1 + float64(len(runes))/typeRate
		}
		life = max(life, p.hold+0.5) // it stands while he says it, and a moment after
		t := now - p.at
		if t > life || p.cut > 0 && now-p.cut > flashCut {
			continue
		}
		keep = append(keep, p)
		if t < 0 {
			continue
		}
		f := float32(t / life)
		size, rise := p.size, 90*f
		if p.big {
			rise = 0 // it stands still while it is written
		}
		c := p.color
		// it fades out gently, eased at both ends, not in a straight line
		alpha := 1.0
		if f > 0.6 {
			alpha = 1 - easeInOut((float64(f)-0.6)/0.4)
		}
		if p.cut > 0 {
			alpha *= 1 - easeInOut((now-p.cut)/flashCut)
		}
		c.A = uint8(float64(c.A) * alpha)
		y := p.y - rise - size*look.TextScale()/2
		if p.slot {
			y = p.y - g.capOffsetIn(g.titleFont, size)
		}
		// a light edge, so the text stands out over the staff and the buttons
		edge := look.Background
		// drawn four times over itself, the edge would stay when the text is
		// nearly gone: each a share, so the four together are as faint as it
		edge.A = uint8(255 * (1 - math.Pow(1-float64(c.A)/255, 0.25)))
		font := g.digitFont
		if p.big {
			font = g.titleFont
		}
		if p.big {
			// like a text generator: the letters come one after another; the
			// line stands where the whole of it will, so nothing moves
			n := min(len(runes), int(t*typeRate)+1)
			shown := string(runes[:n])
			x := p.x - g.widthIn(font, p.text, size)/2
			if p.slot {
				x = p.x - g.inkLeft(font, p.text, size)
			}
			if p.level >= 1 {
				g.drawLively(p, font, n, x, y, t, c, edge)
				continue
			}
			// a light edge, to stand out over the staff
			for _, d := range [][2]float32{{-3, 0}, {3, 0}, {0, -3}, {0, 3}} {
				drawLetters(font, shown, x+d[0], y+d[1], size, edge)
			}
			drawLetters(font, shown, x, y, size, c)
			continue
		}
		if p.level >= 1 {
			// points in the mood of their luck, rising
			x := p.x - g.widthIn(font, p.text, size)/2
			g.drawLively(p, font, len(runes), x, y, t, c, edge)
			continue
		}
		g.centredIn(font, p.text, p.x, y, size, c)
	}
	j.pops = keep
}

// drawLively draws the first n letters of a strong flash, one by one,
// t seconds after it began. Level 1 swells softly, 2 beats once, as the
// last letter lands;
// 3 dances too, the letters bobbing in a wave; 4 does both and each
// letter runs through the colours of the game.
func (g *Game) drawLively(p popup, font rl.Font, n int, x, y float32,
	t float64, c, edge rl.Color) {
	runes := []rune(p.text)
	size := p.size
	// the beat: a swell when the word is written out whole
	done := float64(len(runes)) / typeRate
	size *= swell(t-done, moodBeat(p.level))
	around := [][2]float32{{-3, 0}, {3, 0}, {0, -3}, {0, 3}}
	for i := range n {
		// measured as written: a piece is no word to translate
		left := measure(font, string(runes[:i]), size*look.TextScale())
		dy := float32(0)
		if p.level >= 3 {
			dy = 5 * float32(math.Sin(t*9-float64(i)*0.7))
		}
		ink := c
		if p.level >= 4 {
			ink = moodInk(p.level, t, i)
			ink.A = c.A
		}
		ch := string(runes[i])
		lx, ly := x+left, y+dy-(size-p.size)*0.6
		for _, d := range around {
			drawLetters(font, ch, lx+d[0], ly+d[1], size, edge)
		}
		drawLetters(font, ch, lx, ly, size, ink)
	}
}

// easeInOut eases t from 0 to 1: slow at the start and the end.
func easeInOut(t float64) float64 {
	t = min(1, max(0, t))
	return t * t * (3 - 2*t)
}

// flashCut is how long a flash takes to fade when the question it belongs
// to goes, together with its notes.
const flashCut = 0.35

// fadeFlashes makes the flashes now standing fade with the question.
func (g *Game) fadeFlashes(now float64) {
	for i := range g.juice.pops {
		if g.juice.pops[i].big && g.juice.pops[i].cut == 0 {
			g.juice.pops[i].cut = now
		}
	}
}

// flashesWritten is when the flashes now standing are written out to their
// last letter, and a moment to see them whole: not before then does an
// answer go on by itself.
func (g *Game) flashesWritten() float64 {
	t := 0.0
	for _, p := range g.juice.pops {
		if p.big && p.cut == 0 {
			t = max(t, p.at+float64(len([]rune(p.text)))/typeRate+0.35)
		}
	}
	return t
}

// typeRate is how many letters a second a flash is written at.
const typeRate = 26

// rollScore moves the drawn score towards the real one.
func (g *Game) rollScore() int {
	j := &g.juice
	// the more luck, the quicker it rolls
	speed := 9 + 4*float32(j.chipLevel)
	gap := float32(j.score) - j.shown
	j.shown += gap * min(1, look.FrameSeconds()*speed)
	if math.Abs(float64(float32(j.score)-j.shown)) < 0.5 {
		j.shown = float32(j.score)
	}
	return int(j.shown + 0.5)
}

// scoreChipRect is the score box in the phone's header, left of the stars.
func (g *Game) scoreChipRect(stars rl.Rectangle) rl.Rectangle {
	r, _ := g.scoreChip(stars)
	return r
}

// scoreChip is the score box and the size of its digits. It is as wide as
// what is in it: the note (whose flags are the combo) and the score. It
// stays between the camera hole and the stars; a score too wide for that
// room is set smaller.
func (g *Game) scoreChip(stars rl.Rectangle) (rl.Rectangle, float32) {
	shown := fmt.Sprint(max(g.juice.score, 0))
	width := func(size float32) float32 {
		digits := g.widthIn(g.digitFont, shown, size)
		return scoreGlyph() + 12 + digits + 2*18
	}
	right := stars.X - look.Pad
	room := right
	if c, ok := cutout(); ok && c.Y < stars.Y+stars.Height && c.X+c.Width < right {
		room = right - (c.X + c.Width) // keep out of the camera hole
	}
	size := float32(30)
	for size > 16 && width(size) > room {
		size--
	}
	w := width(size)
	return rl.NewRectangle(right-w, stars.Y, w, stars.Height), size
}

// scoreNote is the note in the score chip, which shows the combo: a
// crotchet at ×1, and a flag more for each step, in gold, up to four at
// ×5; faster notes for a faster run. As the combo grows it beats (f is
// how much bigger it is drawn); when a wrong answer breaks it, it flashes
// red as a crotchet again.
func (g *Game) scoreNote(now float64) (key material.SugarKey, f float32) {
	j := &g.juice
	c := g.comboTier()
	switch {
	case c > j.comboSeen:
		j.comboAt = now
	case c < j.comboSeen:
		j.comboLostAt = now
	}
	j.comboSeen = c
	key = material.SugarKey{Colour: comboColour(c, now), Filled: true, Note: true}
	key.Flags = min(c-1, 4)
	key.Metal = c > 1 // bronze, silver, gold, diamond: polished
	if gone := now - j.comboLostAt; j.comboLostAt > 0 && gone < 0.5 {
		key.Colour = look.Wrong // broken
	}
	return key, swell(now-j.comboAt, 0.35)
}

// comboTier is the step the score box shows: the combo, 1 to 5 (a
// rainbow above diamond was tried and dropped, 2026-12-11).
func (g *Game) comboTier() int { return g.combo() }

// comboColour is the colour of the score's note at tier c: ink, then
// bronze, silver and gold, diamond's ice at ×5, and the rainbow, its hue
// running round.
func comboColour(c int, now float64) rl.Color {
	if c == 1 {
		return look.Ink
	}
	if m := comboMetal(c); m != nil {
		return m[2] // the metal's middle tone
	}
	if c == 5 {
		return rl.NewColor(190, 225, 245, 255) // ice
	}
	// the last: the rainbow, its hue running round
	hue := float32(math.Mod(now*90, 360))
	return rl.ColorFromHSV(hue, 0.6, 0.95)
}

// drawComboBox draws the score's box at base, grown to box: it takes the
// colour of the combo, bevelled metal (Fasa): bronze, silver, gold,
// diamond; and the note in it the same metal. At ×1 it is a plain box,
// or none when plain is false (the Mac's row has no boxes). It returns
// the box's colour, colKey for plain or none.
func (g *Game) drawComboBox(base, box rl.Rectangle, round look.Corners,
	note *material.SugarKey, now float64, plain bool) rl.Color {
	c := g.comboTier()
	g.warmCombo(base, round)
	if c <= 1 {
		if plain {
			material.DrawPuffy(box, round, look.KeyFill, false)
		}
		return look.KeyFill
	}
	fill := comboColour(c, now)
	if note.Colour != look.Wrong {
		// the note in the box's own metal, a deeper band of it, so it
		// looks of a piece with the box and still stands out
		note.Colour, note.Metal = material.Hex(0x2f6aa8), false // diamond's deep ice
		if kind, ok := g.comboFace(); ok {
			// struck into the box, as the number is (satin.go)
			*note = material.SugarKey{Filled: true, Note: true,
				Flags: note.Flags, Emboss: true,
				Satin: material.FaceMetals[kind]}
		}
	}
	kind := material.FaceDiamond
	if c <= 4 {
		// metal stands by itself: a cushion under it, with its lip
		// and glow, was lit otherwise than the metal
		kind = material.FaceKind(c - 2)
	} else {
		material.DrawPuffy(box, round, fill, false) // raised, as on the sheet
	}
	material.DrawFace(base, box, round, kind)
	return fill
}

// warmWait counts the frames since warmCombo last made something.
var warmWait int

// warmCombo makes what the steps of the combo above this one will
// show: the box's face, its struck digits and its note. Made in the
// frame the combo came, they stopped the game for a moment (Sak 135).
// One thing a frame, the nearest step first, and in a frame without
// sound if one comes soon.
func (g *Game) warmCombo(base rl.Rectangle, round look.Corners) {
	warmWait++
	if look.Busy != nil && look.Busy() && warmWait < 30 {
		return
	}
	for c := g.comboTier() + 1; c <= 5; c++ {
		if g.warmStep(c, base, round) {
			warmWait = 0
			return
		}
	}
}

// warmStep makes one thing step c of the combo lacks, and tells
// whether it made any.
func (g *core) warmStep(c int, base rl.Rectangle, round look.Corners) bool {
	flags := min(c-1, 4)
	if c == 5 {
		if _, made := material.FaceFor(base, round, material.FaceDiamond); made {
			return true
		}
		note := material.SugarKey{Colour: material.Hex(0x2f6aa8), Filled: true, Note: true,
			Flags: flags}
		_, had := material.SugarCache[note]
		material.SugarTexture(note)
		return !had
	}
	kind := material.FaceKind(c - 2)
	if _, made := material.FaceFor(base, round, kind); made {
		return true
	}
	if _, ok := embossFonts[kind]; !ok && g.digitFont.Texture.ID != 0 {
		g.embossFont(kind)
		return true
	}
	note := material.SugarKey{Filled: true, Note: true, Flags: flags,
		Emboss: true, Satin: material.FaceMetals[kind]}
	_, had := material.SugarCache[note]
	material.SugarTexture(note)
	return !had
}

// comboMetal is the metal of combo c: bronze, silver, gold; nil for none
// (×1) and for the rainbow (×5).
func comboMetal(c int) material.MetalColours {
	switch c {
	case 2:
		return material.MetalBronze
	case 3:
		return material.MetalSilver
	case 4:
		return material.MetalGold
	}
	return nil
}

// scoreGlyph is the width of the score's note glyph.
func scoreGlyph() float32 { return 26 * look.TextScale() }

// drawScoreChip shows the score, and in its note the combo.
func (g *Game) drawScoreChip(stars rl.Rectangle, now float64) {
	r, size := g.scoreChip(stars)
	shown := fmt.Sprint(g.rollScore())
	// the number never grows nor changes colour (taken out 2026-12-11)
	const f = float32(1)
	round := look.Corners{look.Small, look.Small, look.Small, look.Small}
	note, beat := g.scoreNote(now)
	// the box stands still; only the note beats, at ×1
	fill := g.drawComboBox(r, r, round, &note, now, true)
	if _, metal := g.comboFace(); metal {
		beat = 1 // struck in metal: it is part of it, still
	}
	cy := r.Y + r.Height/2
	gr := scoreGlyph() / 2
	noteX, x := g.scoreLayout(r, gr, shown, size*f, note.Flags)
	material.DrawSugar(noteX, noteMid(cy, gr, note.Flags), gr*beat, note,
		rl.White)
	ink := look.Ink
	// no bar under it for the way to the record (dropped 2026-12-11)
	g.scoreDigits(shown, x, g.digitsTop(cy, size*f), size*f, ink,
		fill != look.KeyFill)
}

// scoreGap is the room between the note's ink and the number's.
const scoreGap = 9

// scoreLayout sets the note (radius gr) and the number s (at size) in
// box, measured by their ink and not by their boxes: as far from the
// box's left edge to the note as from the number to its right edge. It
// gives the note's centre and where the number is drawn from.
func (g *Game) scoreLayout(box rl.Rectangle, gr float32, s string,
	size float32, flags int) (noteX, digitsX float32) {
	nl, nr := noteInk(flags)
	dl, dr := g.digitInk(s, size)
	noteW := (nr - nl) * gr
	gap := scoreGap * look.TextScale()
	x := box.X + (box.Width-noteW-gap-(dr-dl))/2
	return x - nl*gr, x + noteW + gap - dl
}

// digitInk is where the ink of the number s at size begins and ends,
// from where it is drawn: its first glyph's left edge and its last
// glyph's right edge, without the empty room the font keeps round them.
func (g *kit) digitInk(s string, size float32) (left, right float32) {
	f := g.digitFont
	rs := []rune(s)
	if len(rs) == 0 || f.BaseSize == 0 {
		return 0, g.widthIn(f, s, size)
	}
	k := size * look.TextScale() / float32(f.BaseSize)
	first := rl.GetGlyphInfo(f, rs[0])
	last := rl.GetGlyphInfo(f, rs[len(rs)-1])
	end := float32(last.OffsetX + last.Image.Width)
	slack := (float32(last.AdvanceX) - end) * k
	return float32(first.OffsetX) * k, g.widthIn(f, s, size) - slack
}

var noteInks = map[int][2]float32{}

// noteInk is where the ink of a note with flags begins and ends, left
// and right of its centre, in parts of its radius.
func noteInk(flags int) (left, right float32) {
	if v, ok := noteInks[flags]; ok {
		return v[0], v[1]
	}
	const s = 200.0
	key := material.SugarKey{Filled: true, Note: true, Flags: flags}
	lo, hi := s, 0.0
	for y := 0.5; y < s; y++ {
		for x := 0.5; x < s; x++ {
			if material.InShape(key, x, y, s, 1) {
				lo, hi = min(lo, x), max(hi, x)
			}
		}
	}
	r := s / 2 * 0.86 // the radius inShape draws within
	v := [2]float32{float32((lo - s/2) / r), float32((hi - s/2) / r)}
	noteInks[flags] = v
	return v[0], v[1]
}

var noteInksV = map[int][2]float32{}

// noteInkV is the same up and down: where the note's ink begins above
// its centre and ends below it, in parts of its radius.
func noteInkV(flags int) (top, bottom float32) {
	if v, ok := noteInksV[flags]; ok {
		return v[0], v[1]
	}
	const s = 200.0
	key := material.SugarKey{Filled: true, Note: true, Flags: flags}
	lo, hi := s, 0.0
	for y := 0.5; y < s; y++ {
		for x := 0.5; x < s; x++ {
			if material.InShape(key, x, y, s, 1) {
				lo, hi = min(lo, y), max(hi, y)
			}
		}
	}
	r := s / 2 * 0.86
	v := [2]float32{float32((lo - s/2) / r), float32((hi - s/2) / r)}
	noteInksV[flags] = v
	return v[0], v[1]
}

// noteMid is the centre to draw a note of radius gr at, so that its ink
// stands as far above cy as below it.
func noteMid(cy, gr float32, flags int) float32 {
	top, bottom := noteInkV(flags)
	return cy - (top+bottom)/2*gr
}
