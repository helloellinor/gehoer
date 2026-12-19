package game

import (
	"fmt"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"math"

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
	// a Vekeprøve left half way is not taken: it waits for the next
	// gjentaking, and nothing else is answered as it
	g.weeklyTest = weeklyTest{}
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
			y = p.y - g.CapOffsetIn(g.TitleFont, size)
		}
		// a light edge, so the text stands out over the staff and the buttons
		edge := look.Background
		// drawn four times over itself, the edge would stay when the text is
		// nearly gone: each a share, so the four together are as faint as it
		edge.A = uint8(255 * (1 - math.Pow(1-float64(c.A)/255, 0.25)))
		font := g.DigitFont
		if p.big {
			font = g.TitleFont
		}
		if p.big {
			// like a text generator: the letters come one after another; the
			// line stands where the whole of it will, so nothing moves
			n := min(len(runes), int(t*typeRate)+1)
			shown := string(runes[:n])
			x := p.x - g.WidthIn(font, p.text, size)/2
			if p.slot {
				x = p.x - g.InkLeft(font, p.text, size)
			}
			if p.level >= 1 {
				g.drawLively(p, font, n, x, y, t, c, edge)
				continue
			}
			// a light edge, to stand out over the staff
			for _, d := range [][2]float32{{-3, 0}, {3, 0}, {0, -3}, {0, 3}} {
				kit.DrawLetters(font, shown, x+d[0], y+d[1], size, edge)
			}
			kit.DrawLetters(font, shown, x, y, size, c)
			continue
		}
		if p.level >= 1 {
			// points in the mood of their luck, rising
			x := p.x - g.WidthIn(font, p.text, size)/2
			g.drawLively(p, font, len(runes), x, y, t, c, edge)
			continue
		}
		g.CentredIn(font, p.text, p.x, y, size, c)
	}
	j.pops = keep
}
