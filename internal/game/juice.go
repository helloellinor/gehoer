package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/voice"
	"math"
	"slices"
	"unicode/utf8"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The score of a run, as it shows: the points (internal/praise) rise,
// the combo grows, and a wrong answer breaks it. Each lesson, free
// practice and repetition keep their own record.

const (
	// seconds a right answer shows before the next question
	advanceRight = 0.5
	advanceTone  = 1.2 // the same, after a wrong name of the hidden tone
)

// buzzOff is the setting that keeps the phone still.
var buzzOff bool

func buzz(kind int) {
	if !buzzOff && platform.Haptic != nil {
		platform.Haptic(kind)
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
	// grows in with an overshoot, and rises less; in the title font
	big bool
	// in the flash spot: written from x, y is the top of its capitals
	slot  bool
	hold  float64 // at least so long it stands: while he says it
	level int     // how strong: 2 beats once, 3 dances, 4 in all colours
	// when it was made to fade, with the notes it named (fadeFlashes);
	// 0: not
	cut float64
}

type spark struct {
	x, y, vx, vy, r float32
	at              float64
	color           rl.Color
}

type juice struct {
	praise.Run // the score, and the record it is to beat
	// the centre of the last flash, where its sparks fly from
	flashCentre rl.Vector2
	shown       float32 // the score as drawn, rolling up to Score
	key         string  // where the record is kept
	xpStart     int     // the total points when the run began
	// when points were last added: the score chip swells
	gainAt  float64
	rightAt float64 // when the last answer was right: its button swells
	// when the last wrong answer came: the screen shakes
	shakeAt   float64
	joltAt    float64 // when a jackpot came: the picture jumps up
	gainLevel int     // the luck of the points being gained: their mood
	chipLevel int     // the mood of the last points, for the score chip
	// the combo a frame ago (tickCombo): to see it grow or break
	comboSeen   int
	comboAt     float64 // when the combo last grew: its pill beats
	comboLostAt float64 // when a wrong answer broke it: the note goes red
	advanceAt   float64 // when to go on to the next question; 0 for never
	pops        []popup
	sparks      []spark
	fliers      []flier      // stars on their way to the bank
	popsAt      []laterSound // confetti still to come, its sound with it
	starLandAt  float64      // when the last one lands: the chip swells
	// a star was won in this run: the gold frame round the piano is not
	// needed
	starWon bool
	// by shape: right in a row in this run, so its name need not be said
	// each time
	known    map[int]int
	electric bool // «Du er elektrisk!» has been said in this run
}

// combo is the multiplier now (praise.Combo).
func (g *Game) combo() int { return praise.Combo(g.streak) }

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
	return drill.LessonKey(g.Programs[g.program].ID, g.lessonNo)
}

// startRun clears the score for a new lesson or session.
func (g *Game) startRun() {
	key := g.scoreKey()
	g.juice = juice{Run: praise.Run{Best: g.Progress.Scores[key]},
		key: key, xpStart: g.Progress.XP}
	g.board = board{}
	// a Vekeprøve left half way is not taken: it waits for the next
	// gjentaking, and nothing else is answered as it
	g.weeklyTest = weeklyTest{}
}

// gain adds points, shows them rising from (x, y), keeps the record, and
// says what there is to say of it.
func (g *Game) gain(points int, x, y float32, now float64) {
	st := voice.Style{Color: look.Star, Size: 40, Down: 70}
	switch g.gainQuiet(points, x, y, now) {
	case praise.NewRecord:
		// Jackpot's mood: every colour, and the picture jumps
		st.Size, st.Level = 56, 4
		g.speak("Ny rekord!", st, func() {
			g.juice.joltAt = look.Seconds()
			g.recordSparks()
		})
	case praise.RecordNear:
		g.speak("Rekordjakt", st)
	}
}

// recordSparks are the sparks and the buzz of a new record, as it is said.
func (g *Game) recordSparks() {
	t := look.Seconds()
	c := g.juice.flashCentre
	g.burst(c.X, c.Y, 24,
		[]rl.Color{look.Star, look.Shade(look.Star, 1.25)}, t)
	buzz(hapticHeavy)
}

// gainQuiet adds points as gain does, but leaves it to the caller to say
// what they have to tell of the record.
func (g *Game) gainQuiet(points int, x, y float32,
	now float64) praise.News {
	j := &g.juice
	news := j.Gain(points, g.mode == modeBlitz)
	j.gainAt = now
	g.Progress.XP += points
	// the points rise in the mood of their luck (set by onRight)
	lv := j.gainLevel
	j.chipLevel = lv // and the score chip beats in it
	j.pops = append(j.pops, popup{text: fmt.Sprintf("+%d", points),
		x: x, y: y, at: now, size: moodSize(lv),
		color: moodInk(lv, 0, 0), level: lv})
	if !g.Progress.RecordScore(j.key, j.Score) {
		g.Progress.Save()
	}
	return news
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
		s := g.phoneLayoutNow().Staff
		return s.X + s.Width/2, s.Y + s.Height/2
	}
	st := g.macStaff()
	return st.X + st.Width/2, st.Y + st.Height/2
}

// starCentre is where the stars are counted.
func (g *Game) starCentre() (float32, float32) {
	if look.Touch {
		r := g.starChipRect(g.headerNow(g.mode == modeFree).Stars)
		return r.X + r.Width/2, r.Y + r.Height/2
	}
	return g.macStarCentre()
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
	if g.Screen != commons.ScreenExercise || g.juice.shakeAt == 0 ||
		since > length {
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
	if g.Screen != commons.ScreenExercise || g.juice.joltAt == 0 ||
		since > length {
		return rl.Vector2{}
	}
	t := since / length
	lift := 14 * math.Sin(t*math.Pi*3) * (1 - t)
	return rl.NewVector2(0, -float32(lift))
}

// playPops plays the confetti's sounds whose moment has come.
func (j *juice) playPops(now float64) {
	waiting := j.popsAt[:0]
	for _, l := range j.popsAt {
		if l.at <= now {
			l.clip.Play()
		} else {
			waiting = append(waiting, l)
		}
	}
	j.popsAt = waiting
}

// tick plays the sounds now due, and drops the sparks, the texts and the
// stars whose time is over. Drawing them changes nothing.
func (j *juice) tick(now float64) {
	j.playPops(now)
	j.sparks = slices.DeleteFunc(j.sparks,
		func(s spark) bool { return s.over(now) })
	j.pops = slices.DeleteFunc(j.pops,
		func(p popup) bool { return p.over(now) })
	j.fliers = slices.DeleteFunc(j.fliers,
		func(f flier) bool { return f.over(now) })
}

// sparkLife is how long a spark flies, in seconds.
const sparkLife = 0.75

func (s spark) over(now float64) bool {
	return float32(now-s.at) > sparkLife
}

// life is how long the text is shown, in seconds.
func (p popup) life() float64 {
	life := 0.9
	if p.big {
		// written out letter by letter, then held a moment
		n := utf8.RuneCountInString(p.text)
		life = 1.1 + float64(n)/typeRate
	}
	// it stands while he says it, and a moment after
	return max(life, p.hold+0.5)
}

func (p popup) over(now float64) bool {
	return now-p.at > p.life() || p.cut > 0 && now-p.cut > flashCut
}

// drawJuice draws the sparks and the rising texts over everything else.
// The clock may have gone on a little since tick, so what is over by now
// is passed by here too.
func (g *Game) drawJuice(now float64) {
	j := &g.juice
	defer g.drawFliers(now) // over everything
	const gravity = 1400
	for _, s := range j.sparks {
		t := float32(now - s.at)
		if t < 0 || s.over(now) {
			continue
		}
		x, y := s.x+s.vx*t, s.y+s.vy*t+gravity*t*t/2
		c := s.color
		c.A = uint8(255 * (1 - t/sparkLife))
		effects.AddSpark(x, y, s.r*(1-t/sparkLife*0.5), c)
	}
	effects.DrawSparks()

	for _, p := range j.pops {
		t := now - p.at
		if t < 0 || p.over(now) {
			continue
		}
		runes := []rune(p.text)
		f := float32(t / p.life())
		size, rise := p.size, 90*f
		if p.big {
			rise = 0 // it stands still while it is written
		}
		c := p.color
		// it fades out gently, eased at both ends, not in a straight
		// line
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
		// a light edge, so the text stands out over the staff and the
		// buttons
		edge := look.Background
		// drawn four times over itself, the edge would stay when the
		// text is nearly gone: each a share, so the four together are
		// as faint as it
		edge.A = uint8(255 * (1 - math.Pow(1-float64(c.A)/255, 0.25)))
		font := g.DigitFont
		if p.big {
			font = g.TitleFont
		}
		if p.big {
			// like a text generator: the letters come one after
			// another; the line stands where the whole of it will,
			// so nothing moves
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
			for _, d := range [][2]float32{{-3, 0}, {3, 0}, {0, -3},
				{0, 3}} {
				kit.DrawLetters(font, shown, x+d[0], y+d[1],
					size, edge)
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
}
