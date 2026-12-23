package game

import (
	"gehoer/internal/drill"
	"gehoer/internal/quiz"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The game's side of the exercises that have a page and a package of
// their own: thin bridges that open them and tell them what they ask of
// the game round them. Rhythm's are in rhythm.go.

// pageFrame is what such a page asks of the game (ladder.Frame and
// signature.Frame). The menu pages have menuFrame, which reaches only what
// every screen shares; this one reaches the whole game, for an answer to
// count.
type pageFrame struct{ g *Game }

// BackPressed reports whether the way back is asked.
func (f pageFrame) BackPressed() bool { return f.g.backPressed() }

// KeyHit reports whether key k went down this frame (keyHit).
func (f pageFrame) KeyHit(k int32) bool { return keyHit(k) }

// Counted makes an answer count towards the day (habit.go).
func (f pageFrame) Counted(right bool) { f.g.counted(right) }

// StaffRoom is the room a staff stands in (staffIn).
func (f pageFrame) StaffRoom(area rl.Rectangle) rl.Rectangle {
	return f.g.staffIn(area)
}

// startStep opens lesson n of program p, the tone ladder
// (internal/ladder).
func (g *Game) startStep(p, n int) {
	g.program, g.lessonNo = p, n
	g.setKind(quiz.Asked{Kind: drill.KindInterval})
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

// PreviewStep opens the ladder, answered, for a screenshot (cmd/preview).
// Lesson n: 0 in the G clef, 1 in the F clef.
func (g *Game) PreviewStep(n int) {
	for p, pr := range g.Programs {
		if pr.Step {
			g.startStep(p, n)
			g.ladderPage.Answer(true)
			return
		}
	}
}

// startKeySig opens lesson n of program p, faste forteikn
// (internal/signature).
func (g *Game) startKeySig(p, n int) {
	g.program, g.lessonNo = p, n
	g.setKind(quiz.Asked{Kind: drill.KindScale})
	g.signaturePage.Start(n)
}

// updateKeySig runs faste forteikn.
func (g *Game) updateKeySig() { g.signaturePage.Update() }

// drawKeySig draws faste forteikn.
func (g *Game) drawKeySig() { g.signaturePage.Draw() }

// PreviewKeySig opens lesson n, a question that way, answered or not.
func (g *Game) PreviewKeySig(n int, toSign, answered bool) {
	for p, pr := range g.Programs {
		if pr.KeySigs {
			g.startKeySig(p, n)
			q := &g.signaturePage.Question
			q.ToSign = toSign
			if answered {
				g.signaturePage.Answer(q.Place, q.Minor)
			}
			return
		}
	}
}
