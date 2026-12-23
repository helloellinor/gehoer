package game

import (
	"math/rand"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/engraver"
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/units"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Tonestige teaches the half step against the whole step before the
// staff. First the app plays two neighbouring tones and asks: halvt
// steg eller heilt steg? You answer by ear. Then the ladder is shown
// with the two rungs at their true pitch distance, so the reveal
// shows the gap you just judged — tight for a half step, air for a
// whole one.
//
// It rests on Kodály's tone ladder and on sound-before-symbol (the
// pedagogy note, docs/opptaksprove-nmh.md). The app takes every
// teacher role: it plays, it asks, it judges, it shows.

// stepQuestion is the question on the ladder, as keySigQuestion is for
// Faste forteikn: all of it in one place, off the Game.
type stepQuestion struct {
	d         int  // diatonic of the lower note
	bass      bool // this question is in the F clef
	down      bool // the pair sounds high, then low
	shown     bool // answered: the ladder is revealed
	choseHalf bool // the answer given
	asked     int  // questions asked
	right     int  // answered right
}

// startStep opens the tone ladder and asks the first question.
// Lesson n: 0 in the G clef, 1 in the F clef, 2 either, drawn anew.
func (g *Game) startStep(p, n int) {
	g.program, g.lessonNo = p, n
	g.kind = drill.KindInterval
	g.step = stepQuestion{}
	g.Screen = commons.ScreenStep
	g.newStepQuestion()
}

// stepAt reports whether program p is the tone-ladder program.
func (g *Game) stepAt(p int) bool {
	return p >= 0 && g.Programs[p].Step
}

// newStepQuestion picks a neighbouring pair and plays it, nothing shown yet.
// The pair lies anywhere on the staff and two ledger lines past it:
// in the G clef A3..C6, in the F clef C2..E4. It goes up or down.
// Half and whole steps come equally often: the kind is drawn first,
// then a pair of that kind (E–F and B–C are the half steps).
func (g *Game) newStepQuestion() {
	g.step.bass = g.lessonNo == 1 || g.lessonNo == 2 && rand.Intn(2) == 0
	lo, hi := 27, 42 // broken
	if g.step.bass {
		lo, hi = 14, 30 // C2..E4
	}
	half := rand.Intn(7) < 2 // broken
	var pairs []int
	for d := lo; d < hi; d++ {
		if gamut.HalfAbove(d) == half {
			pairs = append(pairs, d)
		}
	}
	g.step.d = pairs[rand.Intn(len(pairs))]
	g.step.down = rand.Intn(2) == 0
	g.step.shown = false
	g.playStepPair()
}

// stepIsHalf reports whether the asked pair is a half step.
func (g *Game) stepIsHalf() bool { return gamut.HalfAbove(g.step.d) }

// stepPair is the pair's two diatonics in the order they sound.
func (g *Game) stepPair() [2]int {
	if g.step.down {
		return [2]int{g.step.d + 1, g.step.d}
	}
	return [2]int{g.step.d, g.step.d + 1}
}

// playStepPair sounds the two tones in order, half a beat apart.
// It plays through playLater, not g.schedule, which only the
// exercise screen pumps.
func (g *Game) playStepPair() {
	g.Player.Stop()
	g.later = g.later[:0]
	for i, d := range g.stepPair() {
		g.playLater(gamut.NaturalMidi(d), 0.15+float64(i)*0.5)
	}
}

// answerStep judges the answer and reveals the ladder.
func (g *Game) answerStep(half bool) {
	// broken: a second answer is taken, and a card is saved
	g.Cards.Introduce(drill.Card{Kind: drill.KindInterval})
	g.step.shown = true
	g.step.choseHalf = half
	g.step.asked++
	right := half == g.stepIsHalf()
	if right {
		g.step.right++
	}
	g.counted(right) // the funnel and the daily goal, as every answer
	g.playStepPair() // hear it again as the ladder shows the truth
}

// ladderNow is where the parts of the page stand now. It is lent.
func (g *Game) ladderNow() *layout.Ladder {
	if look.Touch {
		return g.ladder.From(g.Canvas(), layout.LayLadderPhone)
	}
	return g.ladder.From(g.Canvas(), layout.LayLadderMac)
}

// updateStep takes a tap: back, an answer, replay, or the next.
func (g *Game) updateStep() {
	g.pumpLater()
	if g.backPressed() {
		g.later = g.later[:0]
		g.Player.Stop()
		g.Screen = commons.ScreenProgram
		return
	}
	l := g.ladderNow()
	// each button's key, as its label shows it (LayLadderMac)
	if keyHit(rl.KeySpace) || control.Pressed(l.Replay) {
		g.playStepPair()
	}
	if !g.step.shown {
		if keyHit(numberKeys[0]) || control.Pressed(l.Half) {
			g.answerStep(true)
		} else if keyHit(numberKeys[1]) || control.Pressed(l.Whole) {
			g.answerStep(false)
		}
		return
	}
	if enter() || control.Pressed(l.Next) {
		g.newStepQuestion()
	}
}

// drawStep draws the question, or the revealed ladder.
func (g *Game) drawStep() {
	g.DrawPageHeader("Tonestige")
	l := g.ladderNow()
	if l.Panels {
		control.Dock(l.DockH)
		control.Panel(l.Answers)
	}
	g.drawHonestStaff(l.Top, l.Bottom)
	if g.step.shown {
		control.Pressable(g, l.Half, g.stepAnswerMood(true))
		control.Pressable(g, l.Whole, g.stepAnswerMood(false))
		control.Pressable(g, l.Next, control.Primary)
	} else {
		control.Pressable(g, l.Half, control.Neutral)
		control.Pressable(g, l.Whole, control.Neutral)
		control.Pressable(g, l.Next, control.Disabled)
	}
	control.Pressable(g, l.Replay, control.Neutral)
}

// stepAnswerMood is the mood of an answer button after the reveal:
// right for the correct one, wrong for a wrong choice, else neutral.
func (g *Game) stepAnswerMood(thisHalf bool) control.Mood {
	switch {
	case thisHalf == g.stepIsHalf():
		return control.Right
	case g.step.choseHalf == thisHalf:
		return control.Wrong
	}
	return control.Neutral
}

// The staff's measures, as the exercise screen sets an interval;
// staffWidth reads honestWidth for this screen.
const (
	honestLead    = 170
	honestSpacing = 130
	honestWidth   = 440
)

// drawHonestStaff draws the asked pair on the game's own staff, in
// top..bottom, with the band round it. After the answer the pair turns
// right or wrong, and the lines a half step touches (E, B, F) gold.
func (g *Game) drawHonestStaff(top, bottom float32) {
	const head = "noteheadWhole"
	width := g.staffWidth()
	staff := layout.LayStaff(rl.NewRectangle(0, top, look.ScreenWidth,
		bottom-top), width)
	// the places on the staff where a half step starts (E or H), from
	// just below the bottom line to just above the top one
	var halves []int
	for d := g.step.d - 14; d <= g.step.d+14; d++ {
		if p := g.pos(d); gamut.HalfAbove(d) && p >= -1 && p <= 8 {
			halves = append(halves, p)
		}
	}
	gold := func(l int) rl.Color {
		for _, p := range halves { // a line a half step touches
			if g.step.shown && (2*l == p || 2*l == p+1) {
				return look.NoteStar
			}
		}
		return look.StaffInk
	}
	clef := "gClef"
	if g.step.bass {
		clef = "fClef"
	}
	sb := g.drawStaffBlock(width, clef, staff, gold)
	defer sb.done()
	if g.step.shown {
		// the half steps are gaps, not lines: a gold strip from the
		// lower place to the upper, E–F and H–C
		for _, p := range halves {
			hi := engraver.PosY(sb.y, p+1)
			lo := engraver.PosY(sb.y, p)
			strip := rl.NewRectangle(sb.x, hi, width, lo-hi)
			gold := look.Star
			gold.A = 110
			rl.DrawRectangleRec(strip, gold)
		}
	}
	ink := look.StaffInk
	if g.step.shown {
		ink = look.NoteWrong
		if g.step.choseHalf == g.stepIsHalf() {
			ink = look.NoteRight
		}
	}
	notes := make([]staffNote, 2)
	for k, d := range g.stepPair() {
		x := sb.x + honestLead + float32(k)*honestSpacing
		notes[k] = staffNote{t: gamut.Tone{Diatonic: d}, x: x,
			color: ink}
	}
	// the band round the pair, as the exercise staff pads it
	hw := g.Engraver.GlyphWidth(head)
	ext := units.StaffSpacesToPixels(0.4) // ledger lines reach past
	pad := units.StaffSpacesToPixels(0.6)
	l := notes[0].x - ext - pad
	r := notes[1].x + hw + ext + pad
	drawStaffBand(staffBand(l, r, sb.y), look.Unknown)
	g.engraveNotes(head, notes, sb.y)
	g.Buffer.Execute(g.Renderer)
}

// PreviewStep opens the ladder, answered, for a screenshot (cmd/preview).
// Lesson n: 0 in the G clef, 1 in the F clef.
func (g *Game) PreviewStep(n int) {
	for p, pr := range g.Programs {
		if pr.Step {
			g.startStep(p, n)
			g.answerStep(true)
			return
		}
	}
}
