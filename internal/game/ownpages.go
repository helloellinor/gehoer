package game

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The game's side of the exercises that have a page and a package of
// their own: thin bridges that open them and tell them what they ask of
// the game round them. Rhythm's are in rhythm.go.

// pageFrame is what such a page asks of the game (commons.ExerciseFrame,
// and the rhythm page's rhythm.Frame).
// The way back and the keys are menuFrame's, which reaches only what every
// screen shares; this one reaches the whole game, for an answer to count.
type pageFrame struct {
	menuFrame
	g *Game
}

// Counted makes an answer count towards the day (habit.go).
func (f pageFrame) Counted(right bool) { f.g.counted(right) }

// Felt has the phone tick under the finger.
func (f pageFrame) Felt() { buzz(hapticTick) }

// Ahead is how long the game has yet to say and show what it has begun.
func (f pageFrame) Ahead() float64 {
	return max(f.Voice.Ahead(), f.stage.FlashesOver()-look.Seconds())
}

// StaffRoom is the room a staff stands in (staffIn).
func (f pageFrame) StaffRoom(area rl.Rectangle) rl.Rectangle {
	return f.g.staffIn(area)
}

// Finger is the finger or the mouse, as the question's piano reads it.
func (f pageFrame) Finger() (at rl.Vector2, down bool) { return finger() }

// startStep opens lesson n of program p, the tone ladder
// (internal/ladder). The kind stays as it was, since the choices of the
// question before do too: one without the other, and a choice may be past
// the end of the kind's shapes (TestPagePairs).
func (g *Game) startStep(p, n int) {
	g.openLesson(p, n)
	g.q.leaveCircle()
	g.ladderPage.Start(n)
}

// stepAt reports whether program p is the tone-ladder program.
func (g *Game) stepAt(p int) bool {
	return p >= 0 && g.Programs[p].Step
}

// updateStep runs the tone ladder.
func (g *Game) updateStep() { g.ladderPage.Update() }

// drawStep draws the tone ladder.
func (g *Game) drawStep() { g.ladderPage.Draw() }

// startKeySig opens lesson n of program p, faste forteikn
// (internal/signature). The kind stays, as in startStep.
func (g *Game) startKeySig(p, n int) {
	g.openLesson(p, n)
	g.q.leaveCircle()
	g.signaturePage.Start(n)
}

// updateKeySig runs faste forteikn.
func (g *Game) updateKeySig() { g.signaturePage.Update() }

// drawKeySig draws faste forteikn.
func (g *Game) drawKeySig() { g.signaturePage.Draw() }

// startScaleSteps opens lesson n of program p, neste steg
// (internal/nextstep). The kind stays, as in startStep.
func (g *Game) startScaleSteps(p, n int) {
	g.openLesson(p, n)
	g.q.leaveCircle()
	g.nextstepPage.Start(g.Programs[p].Lessons[n])
}

// updateScaleSteps runs neste steg.
func (g *Game) updateScaleSteps() { g.nextstepPage.Update() }

// drawScaleSteps draws neste steg.
func (g *Game) drawScaleSteps() { g.nextstepPage.Draw() }
