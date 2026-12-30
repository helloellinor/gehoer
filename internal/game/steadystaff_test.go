package game

// The staff stands still. Whole rounds are played, frame by frame, and in
// every frame the staff's box is taken from what Draw draws it from: from
// the first question to the last it may not move or change size by a pixel.
// Notes come and go, answers are right and wrong, levels bring buttons, and
// words, combos and the voice come over it. Only a window that is given
// another size may move it, and a frame later it stands still again.
//
// What moves by design is left out: the whole picture shakes for a moment
// after a wrong answer and jumps at a great combo (effects.Stage's Offset),
// and in gjentaking a card on the circle of fifths has the staff beside the
// circle.
//
// It needs a window, and TestMain makes it.

import (
	"fmt"
	"math"
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/notation"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// steadyStaffMade is what TestMain found that moved, and steadyStaffSeen
// how many frames it looked at.
var (
	steadyStaffMade []string
	steadyStaffSeen int
)

// steadyWindows are the windows the rounds are played in: on the Mac and in
// a browser as they open, wide, and narrower than the canvas may be. On a
// phone only upright: lying down the staff has never kept still, and the
// user wants the phone as it is (2026-12-27).
func steadyWindows() []windowShape {
	none := [4]float32{}
	if look.Touch {
		return []windowShape{
			{"iPhone 8", 750, 1334, none},
			{"a tall phone", 1080, 2392,
				[4]float32{519, 47, 562, 90}},
			{"a tablet", 1536, 2048, none},
		}
	}
	return []windowShape{
		{"1200 x 800", 1200, 800, none},
		{"1440 x 900", 1440, 900, none},
		{"1585 x 1044, the user's", 1585, 1044, none},
		{"2380 x 1546, a full screen", 2380, 1546, none},
		{"2400 x 800, wide", 2400, 800, none},
		{"900 x 800, narrow", 900, 800, none},
		{"480 x 900, very narrow", 480, 900, none},
	}
}

// steadyRound watches the staff through one round.
type steadyRound struct {
	c     *checker
	first rl.Rectangle
	moved bool // told of once
}

// staffBox is the staff itself, its lines from end to end, as Draw places
// it now, on the canvas.
func (g *Game) staffBox() rl.Rectangle {
	v := g.staffNow()
	at := notation.PlaceStaff(v.Length, v.Room)
	h := notation.StaffSpacesToPixels(4)
	return at.ToCanvas(rl.NewRectangle(at.X, at.Y-h, v.Length, h))
}

// frames plays n frames, and looks at the staff in each.
func (r *steadyRound) frames(n int, when string) {
	g := r.c.g
	for range n {
		r.c.tr.now += 0.1
		FitScreen()
		if g.Screen != commons.ScreenExercise {
			return
		}
		g.syncChoiceButtons() // and no picture of the piano: it is slow
		g.Update()
		if g.Screen != commons.ScreenExercise {
			return
		}
		r.look(when)
	}
}

// look compares the staff with where it first stood.
func (r *steadyRound) look(when string) {
	steadyStaffSeen++
	if r.c.rules != nil {
		r.c.rules.frame(r.c.name + ", " + when)
	}
	b := r.c.g.staffBox()
	if r.first == (rl.Rectangle{}) {
		r.first = b
	}
	if r.moved || sameBox(b, r.first) {
		return
	}
	r.moved = true
	r.c.wrongf("question %d, %s: the staff at %.1f, not %.1f",
		r.c.g.asked, when, b, r.first)
}

// sameBox reports whether two boxes are the same, but for the last bits of
// their numbers.
func sameBox(a, b rl.Rectangle) bool {
	for _, d := range []float32{a.X - b.X, a.Y - b.Y,
		a.Width - b.Width, a.Height - b.Height} {
		if math.Abs(float64(d)) > 0.01 {
			return false
		}
	}
	return true
}

// question plays the question now asked: heard, answered, the words and the
// comparison after it, and the bonus round's name typed and passed over.
func (r *steadyRound) question(right bool) {
	g := r.c.g
	r.frames(2, "asked")
	g.q.unlockAt = 0
	choice := g.q.Choice
	if !right {
		n := len(g.q.lesson.Choices)
		choice = (choice + 1 + g.asked%max(1, n-1)) % n
	}
	how := rightOrWrong(right)
	g.answer(choice)
	r.frames(5, "answered "+how)
	if g.q.bonus.Open() {
		g.q.bonus.Typed = "c"
		r.frames(2, "naming the tone")
	}
}

// round plays up to n questions from start, every third wrong.
func (c *checker) round(name string, n int, start func(g *Game)) {
	g := c.g
	c.name, c.tr.name = name, name
	g.q = question{}
	voice, tongue := g.Progress.VoiceOff, g.Tongue
	c.tr.fresh()
	g.Progress.VoiceOff, g.Tongue = voice, tongue
	start(g)
	r := &steadyRound{c: c}
	for i := range n {
		if g.Screen != commons.ScreenExercise {
			return
		}
		r.question(i%3 != 2)
		if g.Screen != commons.ScreenExercise {
			return
		}
		if !g.q.weeklyTest.Running {
			g.next()
		}
	}
}

// makeSteadyStaff plays the rounds in every window.
func makeSteadyStaff() []string {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return []string{fault}
	}
	tr.home = "" // nothing is saved: thousands of answers are given
	c := &checker{tr: tr, g: tr.g}
	c.g.TitleFont = widened(c.g.TitleFont, unionWidth)
	c.rules = &threeRules{g: c.g, told: map[string]bool{}}
	defer func() { c.rules.tell() }() // to TestThreeRules
	windows := steadyWindows()
	now := windows[0]
	p := new(fakePlatform).Platform()
	p.WindowSize = func() (float32, float32) { return now.w, now.h }
	p.DrawScale = func() float32 { return 1 }
	p.Cutout = func() [4]float32 { return now.hole }
	applyPlatform(p)
	pointer := look.Pointer
	look.Pointer = func() rl.Vector2 { return rl.NewVector2(-1, -1) }
	defer func() { look.Pointer = pointer }()
	for i, w := range windows {
		now = w
		FitScreen()
		c.rules.begin(w.name)
		// by turns with the voice and without, and in each language
		c.g.Progress.VoiceOff = i%2 == 1
		c.g.Tongue = localization.Languages[i%
			len(localization.Languages)]
		c.steadyLessons(w.name, i)
		c.steadyPages(w.name)
		c.steadyScaleSteps(w.name)
		c.steadyRuns(w.name)
	}
	if !look.Touch {
		c.rules.window = ""
		rules := c.rules
		c.rules = nil // the window itself changes
		c.steadyResized(&now)
		c.rules = rules
	}
	return c.found
}

// phoneGrows reports whether a staff of this kind still changes its size on
// a phone: where the shapes have unlike numbers of tones, yours beside the
// right ones may take a longer staff, and upright that is a smaller one. The
// user wants the phone as it is (2026-12-27).
func phoneGrows(k drill.Kind) bool {
	return look.Touch && (k == drill.KindChord || k == drill.KindScale)
}

// steadyPages goes through the pages with a staff of their own, the tone
// ladder and the key signatures: neither the staff's room nor the circle may
// move from question to question.
func (c *checker) steadyPages(window string) {
	g := c.g
	for p, program := range g.Programs {
		if !program.KeySigs && !g.stepAt(p) {
			continue
		}
		for n := range program.Lessons {
			c.tr.fresh()
			g.startLesson(p, n)
			first := g.pagePlaces(program.KeySigs)
			for i := range 8 {
				if program.KeySigs {
					g.signaturePage.Answer(i, i%2 == 1)
				} else {
					g.ladderPage.Answer(i%2 == 0)
				}
				told := g.pagePlaces(program.KeySigs)
				if program.KeySigs {
					g.signaturePage.Ask()
				} else {
					g.ladderPage.Ask()
				}
				asked := g.pagePlaces(program.KeySigs)
				steadyStaffSeen += 2
				if told != first || asked != first {
					c.name = window + ": " + program.ID
					c.wrongf("question %d: %v and %v, "+
						"not %v", i+1, told, asked,
						first)
					break
				}
			}
		}
	}
}

// steadyScaleSteps plays every lesson of neste steg, each question answered
// wrong and then right, in one key and in others: neither the staff nor the
// piano under it may move.
func (c *checker) steadyScaleSteps(window string) {
	g, page := c.g, &c.g.nextstepPage
	for p, program := range g.Programs {
		if !program.ScaleSteps {
			continue
		}
		for n := range program.Lessons {
			c.name = fmt.Sprintf("%s: %s, lesson %d", window,
				program.ID, n+1)
			c.tr.fresh()
			g.startLesson(p, n)
			first := *page.Layout()
			q := &page.Question
			for i := range 30 {
				to := q.Tones[q.Target()].Midi
				wrong := q.Keys[0]
				if wrong == to {
					wrong = q.Keys[1]
				}
				for _, midi := range [...]int{wrong, to} {
					page.Answer(midi)
					steadyStaffSeen++
					l := page.Layout()
					if l.Staff != first.Staff ||
						l.PianoView != first.PianoView {
						c.wrongf("question %d: %v, "+
							"not %v", i+1,
							l.Staff, first.Staff)
						return
					}
				}
				if q.Found {
					q.Next(g.Progress.Sureness)
				}
			}
		}
	}
}

// pagePlaces is where the staff of a page of its own stands, and the topmost
// disc of the circle on that of the key signatures.
func (g *Game) pagePlaces(signs bool) [2]rl.Rectangle {
	if signs {
		l := g.signaturePage.Layout()
		return [2]rl.Rectangle{g.staffIn(l.Staff), l.Circle.Spots[0][0]}
	}
	l := g.ladderPage.Layout()
	return [2]rl.Rectangle{g.staffIn(rl.NewRectangle(0, l.Top,
		look.ScreenWidth, l.Bottom-l.Top))}
}

// steadyLessons plays the lessons on the question's page, and lets those
// that can be listened to be heard. The windows share the lessons between
// them: window number turn has every so manyeth.
func (c *checker) steadyLessons(window string, turn int) {
	for p, program := range c.g.Programs {
		if program.KeySigs || c.g.stepAt(p) || c.g.rhythmAt(p) ||
			program.ScaleSteps {
			continue
		}
		for n := range program.Lessons {
			if (p+n)%len(steadyWindows()) != turn {
				continue
			}
			name := fmt.Sprintf("%s: %s, lesson %d", window,
				program.ID, n+1)
			if phoneGrows(program.Kind) {
				continue
			}
			c.round(name, 6, func(g *Game) { g.startLesson(p, n) })
			if !program.Listens() {
				continue
			}
			c.name = name + ", Lytt"
			c.tr.fresh()
			c.g.startListen(p, n)
			r := &steadyRound{c: c}
			for range 3 {
				r.frames(3, "heard")
				c.g.nextShape()
			}
		}
	}
}

// steadyRuns plays Spel from the first level to past the last, free practice
// in every group with the tones coming every way, gjentaking of every kind
// at once, and a Vekeprøve.
func (c *checker) steadyRuns(window string) {
	c.round(window+": Spel", 3*len(run.BlitzLadder)+9, func(g *Game) {
		g.Progress.BestLevel = 1
		g.startBlitz()
	})
	c.steadySpel(window)
	for i, group := range c.g.Groups {
		if group.Kind == drill.KindRhythm || phoneGrows(group.Kind) {
			continue
		}
		c.steadyFree(window+": free practice, "+group.Title, i)
	}
	c.round(window+": gjentaking", 12, func(g *Game) {
		g.Progress.WeeklyTests = []drill.WeeklyTest{
			{Day: drill.Today()}}
		for s := range 3 {
			for _, k := range []drill.Kind{drill.KindInterval,
				drill.KindChord, drill.KindScale,
				drill.KindDegree} {
				if phoneGrows(k) {
					continue
				}
				g.Cards.Introduce(drill.Card{Kind: k, Shape: s})
			}
		}
		g.startReview()
	})
	c.round(window+": Vekeprøve", 12, func(g *Game) {
		for s := drill.Min2; s <= drill.Octave; s++ {
			g.Cards.Introduce(drill.Card{Kind: drill.KindInterval,
				Shape: s})
		}
		g.startReview()
	})
}

// steadySpel plays one run of Spel up through every level: at each a right
// answer that wins it, and a wrong one, with lives to spare.
func (c *checker) steadySpel(window string) {
	c.name, c.tr.name = window+": Spel, every level", "Spel"
	g := c.g
	c.tr.fresh()
	g.Progress.BestLevel = 1
	g.startBlitz()
	r := &steadyRound{c: c}
	for range len(run.BlitzLadder) + 3 {
		g.q.blitz.Lives = run.MaxLives
		r.question(false)
		g.next()
		g.q.blitz.Pips = run.PipsPerLevel - 1
		r.question(true)
		r.frames(10, "the level won")
		g.next()
	}
	if got := len(g.q.lesson.Choices); got != 12 {
		c.wrongf("ended with %d answers", got)
	}
}

// steadyFree is free practice in group i: on every root of an octave, each
// answer right and with every other in its place, the tones every way.
func (c *checker) steadyFree(name string, i int) {
	c.name, c.tr.name = name, name
	g := c.g
	c.tr.fresh()
	g.Group = i
	g.startLesson(-1, 0)
	r := &steadyRound{c: c}
	n := len(g.q.lesson.Choices)
	for style := range drill.StyleCount {
		g.q.style = style
		for asked := range n {
			for other := range n {
				root := gamut.MiddleC + (asked+other)%7
				sh := g.q.shapeOf(asked)
				if _, simple := gamut.Spell(sh, root); !simple {
					continue // never asked
				}
				g.askOn(asked, root)
				r.frames(1, "asked")
				g.q.unlockAt = 0
				g.answer(other)
				r.frames(1, fmt.Sprintf("%d for %d, style %d",
					other, asked, style))
			}
		}
	}
}

// steadyResized gives the window another size in the middle of a lesson:
// the staff then stands where it stands in a window opened that size, and
// keeps still there.
func (c *checker) steadyResized(now *windowShape) {
	g := c.g
	c.tr.fresh()
	for _, w := range steadyWindows() {
		*now = w
		FitScreen()
		c.name = "a window made " + w.name
		if g.Screen != commons.ScreenExercise {
			g.startLesson(0, 0)
		}
		r := &steadyRound{c: c}
		r.question(true)
		r.question(false)
		g.newQuestion()
		r.frames(2, "asked again")
	}
}

// TestSteadyStaff tells what makeSteadyStaff found.
func TestSteadyStaff(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the rounds need a window: " + windowSkip)
	}
	if steadyStaffSeen < 1000 {
		t.Errorf("only %d frames were looked at", steadyStaffSeen)
	}
	for _, w := range steadyStaffMade {
		t.Error(w)
	}
}
