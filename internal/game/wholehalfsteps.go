package game

import (
	"math/rand"

	"gehoer/internal/engraver"
	"gehoer/internal/renderer"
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

// stepSemis are the semitones of the major scale above do.
var stepSemis = [...]int{0, 2, 4, 5, 7, 9, 11, 12}

// stepNames are the movable-do names of the rungs, bottom do first.
var stepNames = [...]string{"do", "re", "mi", "fa", "sol", "la", "ti", "do"}

// startStep opens the tone ladder and asks the first question.
// Lesson n: 0 in the G clef, 1 in the F clef, 2 either, drawn anew.
func (g *Game) startStep(p, n int) {
	g.program, g.lessonNo = p, n
	g.kind = kindInterval
	g.stepAsked, g.stepRight = 0, 0
	g.screen = screenStep
	g.newStepQ()
}

// stepAt reports whether program p is the tone-ladder program.
func (g *Game) stepAt(p int) bool {
	return p >= 0 && g.programs[p].Step
}

// newStepQ picks a neighbouring pair and plays it, nothing shown yet.
// The pair lies anywhere on the staff and two ledger lines past it:
// in the G clef A3..C6, in the F clef C2..E4. It goes up or down.
// Half and whole steps come equally often: the kind is drawn first,
// then a pair of that kind (E–F and B–C are the half steps).
func (g *Game) newStepQ() {
	g.stepBass = g.lessonNo == 1 || g.lessonNo == 2 && rand.Intn(2) == 0
	lo, hi := 26, 42 // A3..C6, diatonic
	if g.stepBass {
		lo, hi = 14, 30 // C2..E4
	}
	half := rand.Intn(2) == 0
	var pairs []int
	for d := lo; d < hi; d++ {
		if halfAbove(d) == half {
			pairs = append(pairs, d)
		}
	}
	g.stepD = pairs[rand.Intn(len(pairs))]
	g.stepDown = rand.Intn(2) == 0
	g.stepShown = false
	g.playStepPair()
}

// halfAbove: from the note at diatonic d to the next is a half step,
// as from E or B (d%7 is 0 for C).
func halfAbove(d int) bool { return d%7 == 2 || d%7 == 6 }

// diatonicMidi is the white key of diatonic d (28 is C4, midi 60).
func diatonicMidi(d int) int {
	return 12*(d/7+1) + stepSemis[d%7]
}

// stepIsHalf reports whether the asked pair is a half step.
func (g *Game) stepIsHalf() bool { return halfAbove(g.stepD) }

// stepPair is the pair's two diatonics in the order they sound.
func (g *Game) stepPair() [2]int {
	if g.stepDown {
		return [2]int{g.stepD + 1, g.stepD}
	}
	return [2]int{g.stepD, g.stepD + 1}
}

// playStepPair sounds the two tones in order, half a beat apart.
// It plays through playLater, not g.schedule, which only the
// exercise screen pumps.
func (g *Game) playStepPair() {
	g.player.Stop()
	g.later = g.later[:0]
	for i, d := range g.stepPair() {
		g.playLater(diatonicMidi(d), 0.15+float64(i)*0.5)
	}
}

// answerStep judges the answer and reveals the ladder.
func (g *Game) answerStep(half bool) {
	if g.stepShown {
		return
	}
	g.stepShown = true
	g.stepChoseHalf = half
	g.stepAsked++
	if half == g.stepIsHalf() {
		g.stepRight++
	}
	g.playStepPair() // hear it again as the ladder shows the truth
}

// stepLayout places the controls: the two answers in a panel and the
// two controls in a dock, with the band the ladder stands in. On a
// phone they sit on panels; on the Mac they lie on the paper.
type stepLayout struct {
	half, whole, replay, next button
	ansPanel                  rl.Rectangle
	dockH                     float32
	top, bottom               float32
	panels                    bool
}

func (g *Game) stepLayout() stepLayout {
	W, H := ScreenWidth, ScreenHeight
	var l stepLayout
	if touch {
		l.panels = true
		hd := header(false)
		l.top = hd.panel.Y + hd.panel.Height + pad
		l.dockH = controlH + 2*pad
		dockInner := rl.NewRectangle(pad, H-l.dockH+pad,
			W-2*pad, controlH)
		ctl := row(dockInner, 2)
		l.replay = button{rect: ctl[0], label: "Spel om att"}
		l.next = button{rect: ctl[1], label: "Neste"}
		aph := float32(optionH + 2*pad)
		l.ansPanel = rl.NewRectangle(margin2, H-l.dockH-pad-aph,
			W-2*margin2, aph)
		ansInner := rl.NewRectangle(l.ansPanel.X+pad, l.ansPanel.Y+pad,
			l.ansPanel.Width-2*pad, optionH)
		ans := row(ansInner, 2)
		l.half = button{rect: ans[0], label: "Halvt steg"}
		l.whole = button{rect: ans[1], label: "Heilt steg"}
		l.bottom = l.ansPanel.Y - pad
		return l
	}
	col := (W - 3*margin) / 2
	ay := H - 2*buttonH - buttonGap - 40
	cy := ay + buttonH + buttonGap
	l.half = button{rect: rl.NewRectangle(margin, ay, col, buttonH),
		label: "Halvt steg", key: "1"}
	l.whole = button{rect: rl.NewRectangle(2*margin+col, ay, col, buttonH),
		label: "Heilt steg", key: "2"}
	l.replay = button{rect: rl.NewRectangle(margin, cy, col, buttonH),
		label: "Spel om att", key: "mellomrom"}
	l.next = button{rect: rl.NewRectangle(2*margin+col, cy, col, buttonH),
		label: "Neste", key: "return"}
	l.top, l.bottom = 200, ay-pad
	return l
}

// stepRungs gives each rung's bar within the band top..bottom.
// trueSpacing lays them out by semitone (the reveal); otherwise evenly
// (the question, no giveaway).
func (g *Game) stepRungs(trueSpacing bool, top, bottom float32) []button {
	span := float32(stepSemis[len(stepSemis)-1])
	unit := (bottom - top) / span
	h := min(float32(50), unit*0.9) // tight rungs never touch
	w := min(float32(360), ScreenWidth-2*margin2)
	cx := ScreenWidth / 2
	cc := corners{small, small, small, small}
	var out []button
	for i, s := range stepSemis {
		frac := float32(i) / float32(len(stepSemis)-1)
		if trueSpacing {
			frac = float32(s) / span
		}
		y := bottom - (bottom-top)*frac
		r := rl.NewRectangle(cx-w/2, y-h/2, w, h)
		out = append(out, button{rect: r, label: stepNames[i],
			corners: cc})
	}
	return out
}

// updateStep takes a tap: back, an answer, replay, or the next.
func (g *Game) updateStep() {
	g.pumpLater()
	if g.backPressed() {
		g.later = g.later[:0]
		g.player.Stop()
		g.screen = screenProgram
		return
	}
	l := g.stepLayout()
	// each button's key, as its label shows it (stepLayout)
	if keyHit(rl.KeySpace) || pressed(l.replay) {
		g.playStepPair()
	}
	if !g.stepShown {
		if keyHit(numberKeys[0]) || pressed(l.half) {
			g.answerStep(true)
		} else if keyHit(numberKeys[1]) || pressed(l.whole) {
			g.answerStep(false)
		}
		return
	}
	if enter() || pressed(l.next) {
		g.newStepQ()
	}
}

// drawStep draws the question, or the revealed ladder.
func (g *Game) drawStep() {
	title := "Tonestige"
	if touch {
		g.drawMenuHeader(title, "", true)
	} else {
		ty := macTitleY(g.titleFont, macMenuTitle)
		g.title(title, margin, ty, macMenuTitle, colInk)
		g.drawEscUnder(margin, macMenuEscY(g.titleFont))
	}
	l := g.stepLayout()
	if l.panels {
		g.dock(l.dockH)
		g.panel(l.ansPanel)
	}
	g.drawHonestStaff(l.top, l.bottom)
	if g.stepShown {
		g.pressable(l.half, g.stepAnswerMood(true))
		g.pressable(l.whole, g.stepAnswerMood(false))
		g.pressable(l.next, primary)
	} else {
		g.pressable(l.half, neutral)
		g.pressable(l.whole, neutral)
		g.pressable(l.next, disabled)
	}
	g.pressable(l.replay, neutral)
}

// drawStepLadder draws the revealed ladder, the asked pair lit, the
// gap between them named.
func (g *Game) drawStepLadder(top, bottom float32) {
	rungs := g.stepRungs(true, top, bottom)
	cx := ScreenWidth / 2
	rl.DrawLineEx(
		rl.NewVector2(cx, rungs[0].rect.Y+rungs[0].rect.Height/2),
		rl.NewVector2(cx, rungs[7].rect.Y+rungs[7].rect.Height/2),
		3, colMuted)
	for i, b := range rungs {
		m := neutral
		if i == g.stepI || i == g.stepI+1 {
			m = indicative
		}
		g.pressable(b, m)
	}
	word := "heilt steg"
	if g.stepIsHalf() {
		word = "halvt steg"
	}
	a, b := rungs[g.stepI].rect, rungs[g.stepI+1].rect
	g.text(word, a.X+a.Width+20, (a.Y+b.Y)/2, 26, colMuted)
}

// stepAnswerMood is the mood of an answer button after the reveal:
// right for the correct one, wrong for a wrong choice, else neutral.
func (g *Game) stepAnswerMood(thisHalf bool) mood {
	switch {
	case thisHalf == g.stepIsHalf():
		return right
	case g.stepChoseHalf == thisHalf:
		return wrong
	}
	return neutral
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
	var pl phoneLayout
	g.placeStaff(&pl, rl.NewRectangle(0, top, ScreenWidth, bottom-top))
	width := g.staffWidth()
	// the places on the staff where a half step starts (E or H), from
	// just below the bottom line to just above the top one
	var halves []int
	for d := g.stepD - 14; d <= g.stepD+14; d++ {
		if p := g.pos(d); halfAbove(d) && p >= -1 && p <= 8 {
			halves = append(halves, p)
		}
	}
	gold := func(l int) renderer.Color {
		for _, p := range halves { // a line a half step touches
			if g.stepShown && (2*l == p || 2*l == p+1) {
				return inkStar
			}
		}
		return staffInk
	}
	clef := "gClef"
	if g.stepBass {
		clef = "fClef"
	}
	sb := g.drawStaffBlock(width, clef, pl.staff, gold)
	defer sb.done()
	if g.stepShown {
		// the half steps are gaps, not lines: a gold strip from the
		// lower place to the upper, E–F and H–C
		for _, p := range halves {
			hi := engraver.PosY(sb.y, p+1)
			lo := engraver.PosY(sb.y, p)
			strip := rl.NewRectangle(sb.x, hi, width, lo-hi)
			gold := colStar
			gold.A = 110
			rl.DrawRectangleRec(strip, gold)
		}
	}
	ink := staffInk
	if g.stepShown {
		ink = inkWrong
		if g.stepChoseHalf == g.stepIsHalf() {
			ink = inkRight
		}
	}
	notes := make([]staffNote, 2)
	for k, d := range g.stepPair() {
		x := sb.x + honestLead + float32(k)*honestSpacing
		notes[k] = staffNote{t: tone{diatonic: d}, x: x, color: ink}
	}
	// the band round the pair, as the exercise staff pads it
	hw := g.engraver.GlyphWidth(head)
	ext := units.StaffSpacesToPixels(0.4) // ledger lines reach past
	pad := units.StaffSpacesToPixels(0.6)
	l := notes[0].x - ext - pad
	r := notes[1].x + hw + ext + pad
	drawStaffBand(staffBand(l, r, sb.y), colUnknown)
	g.engraveNotes(head, notes, sb.y)
	g.buffer.Execute(g.renderer)
}

// PreviewStep opens the ladder, answered, for a screenshot (forsyn).
// Lesson n: 0 in the G clef, 1 in the F clef.
func (g *Game) PreviewStep(n int) {
	for p, pr := range g.programs {
		if pr.Step {
			g.startStep(p, n)
			g.answerStep(true)
			return
		}
	}
}
