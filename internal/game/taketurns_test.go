package game

// On a phone the staff has one size, and after a wrong answer the right
// notes and yours stand side by side on it where they have room, and else
// take turns (staff's turns.go). Here every chord and scale is answered with
// every other, in the lessons and in free practice, in every window: the
// notes keep clear of each other and stay on the staff, and each tone of the
// comparison has its note there, glowing in its own colour, as it sounds.
// So it is also when the comparison is heard again midway, and nothing of it
// is left on the next question. Where the difference is not played, they take
// turns without a sound.
//
// It needs a window, and TestMain makes it.

import (
	"fmt"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/notation"
	"gehoer/internal/quiz"
	"gehoer/internal/staff"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// takeTurnsMade is what TestMain found wrong, and turnsSeen how many wrong
// answers had their notes side by side, and how many took turns.
var (
	takeTurnsMade []string
	turnsSeen     struct{ beside, turns int }
)

// makeTakeTurns answers wrong in every window of a phone.
func makeTakeTurns() []string {
	if !look.Touch {
		return nil // the Mac's staff is as long as both need
	}
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return []string{fault}
	}
	tr.home = "" // nothing is saved
	c := &checker{tr: tr, g: tr.g}
	// and an unfolded phone, whose staff lying down ends on a key well
	// short of its length
	windows := append(steadyWindows(),
		windowShape{"unfolded, lying", 2208, 1768, [4]float32{}})
	now := windows[0]
	p := new(fakePlatform).Platform()
	p.WindowSize = func() (float32, float32) { return now.w, now.h }
	p.DrawScale = func() float32 { return 1 }
	p.Cutout = func() [4]float32 { return now.hole }
	applyPlatform(p)
	for i, w := range windows {
		now = w
		FitScreen()
		c.turnLessons(w.name, i)
		c.turnFree(w.name, i)
	}
	return c.found
}

// manyTones reports whether the kind's answers have more tones than two.
func manyTones(k drill.Kind) bool {
	return k == drill.KindChord || k == drill.KindScale
}

// turnLessons answers wrong in every lesson with chords or scales; root is
// the first root asked on.
func (c *checker) turnLessons(window string, root int) {
	for p, program := range c.g.Programs {
		if !manyTones(program.Kind) || program.ScaleSteps ||
			program.KeySigs {
			continue
		}
		for n := range program.Lessons {
			c.tr.fresh()
			c.g.Progress.VoiceOff = true
			c.g.startLesson(p, n)
			c.turnPairs(fmt.Sprintf("%s: %s, lesson %d", window,
				program.ID, n+1), root)
		}
	}
}

// turnFree does it in free practice, the tones coming every way.
func (c *checker) turnFree(window string, root int) {
	for i, group := range c.g.Groups {
		if !manyTones(group.Kind) {
			continue
		}
		for style := range drill.StyleCount {
			c.tr.fresh()
			c.g.Progress.VoiceOff = true
			c.g.Group = i
			c.g.startLesson(-1, 0)
			c.g.q.style = style
			c.turnPairs(fmt.Sprintf("%s: free practice, %s, "+
				"style %d", window, group.Title, style), root)
		}
	}
}

// turnPairs answers each choice of the lesson with every other, and tells of
// the first fault.
func (c *checker) turnPairs(name string, root int) {
	g, found := c.g, len(c.found)
	n := len(g.q.lesson.Choices)
	for asked := range n {
		for other := range n {
			root := gamut.MiddleC + (asked+other+root)%7
			_, simple := gamut.Spell(g.q.shapeOf(asked), root)
			if other == asked || !simple {
				continue
			}
			c.name = fmt.Sprintf("%s, %d for %d on %d", name,
				other, asked, root)
			c.tr.now++
			g.askOn(asked, root)
			g.q.unlockAt = 0
			c.turnPair(other)
			c.turnSilent(asked, other, root)
			if len(c.found) > found {
				return
			}
		}
	}
}

// turnPair answers the question now asked with other, and follows the
// comparison to its end, from its middle again, and into the next question.
func (c *checker) turnPair(other int) {
	g := c.g
	asked := g.staffBox()
	c.turnRoom(g.staffNow())
	g.answer(other)
	if g.q.lesson.Written() {
		return
	}
	if len(g.comparison.parts) != 3 {
		c.wrongf("%d parts in the comparison", len(g.comparison.parts))
		return
	}
	if g.staffNow().Turn == staff.SideBySide {
		turnsSeen.beside++
	} else {
		turnsSeen.turns++
	}
	c.turnHeard("heard", asked)

	// heard again while yours stand there
	c.tr.now = g.comparison.parts[1].At + 0.2
	g.replayQuestion()
	if t := g.staffNow().Turn; t == staff.YoursTurn {
		c.wrongf("yours stand there as it begins again")
	}
	c.turnHeard("heard again", asked)

	// and the next question in the middle of yours
	g.replayQuestion()
	c.tr.now = g.comparison.parts[1].At + 0.2
	g.q.unlockAt = 0
	g.newQuestion()
	v := g.staffNow()
	if v.Turn != staff.SideBySide || len(v.Yours) > 0 ||
		g.comparison.playing() {
		c.wrongf("the next question: turn %d, %d of yours", v.Turn,
			len(v.Yours))
	}
	for i, n := range v.Notes(0) {
		if n.Glow.Size > 0 || n.Hidden != (i > 0) {
			c.wrongf("the next question: note %d is %+v", i, n)
		}
	}
	if !sameBox(g.staffBox(), asked) {
		c.wrongf("the next question: the staff at %.1f, not %.1f",
			g.staffBox(), asked)
	}
}

// turnSilent answers asked with other where the difference is not played:
// with it off in the settings, and when the player left in the middle of it.
// Yours and the right ones take turns then too, and nothing sounds.
func (c *checker) turnSilent(asked, other, root int) {
	g := c.g
	wrong := func() {
		c.tr.now++
		g.askOn(asked, root)
		g.q.unlockAt = 0
		g.Timeline.Clear() // the question has been heard
		g.answer(other)
	}
	away := func() {
		g.frameAt = c.tr.now
		c.tr.now += 30
		g.comeBack()
	}
	g.Progress.CompareOff = true
	wrong()
	c.silentTurns("off")

	// away in the middle of the silent turns: they begin again
	c.tr.now = g.comparison.silent + 1.5*silentTurn
	away()
	c.silentTurns("off, and away")

	// asked for: it is played, from the right ones
	c.tr.now = g.comparison.silent + 1.5*silentTurn
	g.replayQuestion()
	if g.staffNow().Turn == staff.YoursTurn || g.comparison.silent != 0 {
		c.wrongf("yours stand there still as it is played")
	}
	g.Progress.CompareOff = false

	// left in the middle of yours, as it is played
	wrong()
	if g.q.lesson.Written() {
		return
	}
	g.Timeline.Clear()
	g.startCompare()
	c.tr.now = g.comparison.parts[1].At + 0.2
	away()
	c.silentTurns("away")

	// and the next question in the middle of yours
	c.tr.now = g.comparison.silent + 1.5*silentTurn
	g.q.unlockAt = 0
	g.newQuestion()
	if v := g.staffNow(); v.Turn != staff.SideBySide ||
		g.comparison.silent != 0 {
		c.wrongf("the silent turns go on in the next question")
	}
}

// silentTurns follows the silent turns from their start, which is now.
func (c *checker) silentTurns(when string) {
	g := c.g
	from := c.tr.now
	if g.comparison.silent != from || g.comparison.playing() ||
		!g.Timeline.Empty() {
		c.wrongf("%s: silent turns from %.1f, not %.1f; playing %v",
			when, g.comparison.silent, from, g.comparison.playing())
		return
	}
	turns := g.staffNow().Turn != staff.SideBySide
	for i, yours := range []bool{false, true, false, true, false, false} {
		c.tr.now = from + (float64(i)+0.5)*silentTurn
		want := staff.SideBySide
		if turns {
			want = staff.RightTurn
			if yours {
				want = staff.YoursTurn
			}
		}
		v := g.staffNow()
		if v.Turn != want {
			c.wrongf("%s: turn %d after %.1f s, want %d", when,
				v.Turn, c.tr.now-from, want)
		}
		c.turnRoom(v)
		for _, n := range v.Notes(0) {
			if n.Hidden || n.Glow.Size > 0 {
				c.wrongf("%s: a note is hidden or glows: %+v",
					when, n)
			}
		}
	}
	c.tr.now = from
}

// turnHeard follows the comparison now queued: every tone as it sounds, and
// the staff when all is over.
func (c *checker) turnHeard(when string, asked rl.Rectangle) {
	g := c.g
	events, found := 0, len(c.found)
	var band rl.Rectangle
	for _, ev := range g.Timeline.Events {
		if len(c.found) > found {
			return // the first fault is enough
		}
		c.tr.now = ev.At + 0.07
		part, _, ok := g.comparison.sounding(c.tr.now)
		if !ok {
			continue
		}
		events++
		v := g.staffNow()
		c.turnNote(when, v, part, ev.Midi)
		c.turnRoom(v)
		var b staff.Band
		b.Jump()
		b.Slide(v, 1)
		if band == (rl.Rectangle{}) {
			band = b.Canvas
		}
		if !sameBox(b.Canvas, band) {
			c.wrongf("%s: the band moves to %.1f from %.1f", when,
				b.Canvas, band)
		}
		if !sameBox(g.staffBox(), asked) {
			c.wrongf("%s: the staff at %.1f, not %.1f", when,
				g.staffBox(), asked)
		}
	}
	if want := 2*len(g.q.Tones) + len(g.q.wrongTones()); events != want {
		c.wrongf("%s: %d tones, want %d", when, events, want)
	}
	c.tr.now = g.comparison.end + 2
	v := g.staffNow()
	if v.Turn == staff.YoursTurn {
		c.wrongf("%s: yours stand there when all is over", when)
	}
	left := map[int]bool{}
	for _, n := range v.Notes(0) {
		if n.Glow.Size > 0 {
			c.wrongf("%s: a glow is left", when)
		}
		if n.Color == look.NoteRight || n.Given {
			left[n.Midi] = true
		}
	}
	for _, t := range g.q.Tones {
		if !left[t.Midi] {
			c.wrongf("%s: %d does not stand there in the end",
				when, t.Midi)
		}
	}
}

// turnNote looks for the note of the tone that sounds: it glows, the
// brightest, in the colour of whose it is.
func (c *checker) turnNote(when string, v staff.View, part quiz.Part,
	midi int) {
	var heard, brightest notation.Note
	shown := 0
	for _, n := range v.Notes(0) {
		if n.Hidden {
			c.wrongf("%s: a note is hidden", when)
		}
		shown++
		if n.Glow.Color.A > brightest.Glow.Color.A {
			brightest = n
		}
		if n.Midi == midi && n.Glow.Size > heard.Glow.Size {
			heard = n
		}
	}
	whose, both := "the right", false
	if part.Yours {
		whose = "yours"
		for _, t := range v.Question.Tones {
			both = both || t.Midi == midi
		}
	}
	if heard.Glow.Size == 0 || brightest.Glow.Color.A !=
		heard.Glow.Color.A {
		c.wrongf("%s: %d of %s sounds, and %d glows", when, midi,
			whose, brightest.Midi)
		return
	}
	want := look.NoteRight
	if part.Yours {
		want = look.NoteWrong
	}
	if heard.Color != want && !heard.Given &&
		(!both || heard.Color != look.NoteRight) {
		c.wrongf("%s: %d of %s has the colour %v", when, midi, whose,
			heard.Color)
	}
	if v.Turn == staff.SideBySide {
		return
	}
	// alone: no more notes than those that sound in this part
	tones := len(v.Question.Tones)
	if part.Yours {
		tones = len(v.Yours)
	}
	if shown != tones {
		c.wrongf("%s: %d notes stand there, and %s are %d", when,
			shown, whose, tones)
	}
}

// turnRoom tells of notes in two columns that touch, and of one past the
// end of the staff or on its clef.
func (c *checker) turnRoom(v staff.View) {
	type ink struct {
		column int
		box    rl.Rectangle
	}
	var seen []ink
	notes := v.Notes(0)
	for _, n := range notes {
		n.Hidden = false // where it will stand
		for _, b := range v.Engraver.NoteBoxes(notation.WholeNote, n,
			0) {
			if b.X < notation.StaffSpacesToPixels(3.4) ||
				b.X+b.Width > v.Length {
				c.wrongf("column %d at %.1f to %.1f on a "+
					"staff of %.1f", n.Column, b.X,
					b.X+b.Width, v.Length)
				return
			}
			for _, s := range seen {
				if s.column != n.Column &&
					rl.CheckCollisionRecs(s.box, b) {
					c.wrongf("columns %d and %d touch: "+
						"%.1f and %.1f", s.column,
						n.Column, s.box, b)
					return
				}
			}
			seen = append(seen, ink{n.Column, b})
		}
	}
}

// TestTakeTurns tells what makeTakeTurns found.
func TestTakeTurns(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the answers need a window: " + windowSkip)
	}
	if !look.Touch {
		return // the Mac's staff has room for both
	}
	t.Logf("looked at %d side by side, %d by turns", turnsSeen.beside,
		turnsSeen.turns)
	if turnsSeen.beside < 100 || turnsSeen.turns < 100 {
		t.Error("too few wrong answers were looked at")
	}
	for _, w := range takeTurnsMade {
		t.Error(w)
	}
}
