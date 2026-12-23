package game

import (
	"gehoer/internal/gamut"
	"gehoer/internal/notation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The key signature in the circle's lessons (Sak 147). The circle is
// learned as sound, place and sign together: listeners hear how far
// apart keys lie along the circle (Krumhansl and Kessler 1982), and
// near keys are those whose signatures differ by one sign (Janata
// 2002). No study tells how the circle is best taught; so this rests
// on those two and on teachers' practice: the keys first, then their
// signs, much repeated.
//
// In a lesson that is heard, the home key's signature stands on the
// stave, and the new key's once it is answered: the step round the
// circle is seen as a sign more or less. In a lesson that is read
// (Program.Signs) the new key's signature is the question.

// signatureRead reports whether the new key's signature is the question,
// read before anything is heard (Program.Signs).
func (g *Game) signatureRead() bool { return g.traits.SignatureRead }

// drawSignature writes the signature of the circle's key now, from x.
func (g *Game) drawSignature(buf *notation.CommandBuffer,
	x, staffY float32, ink rl.Color) {
	place := g.circleHome()
	if g.answered || g.signatureRead() {
		place, _ = g.circlePlace(g.lesson.Choices[g.q.Choice])
	}
	down := 0
	if g.bass() {
		down = 2 // the F clef: every sign a line lower
	}
	sign, at := gamut.KeySignature(gamut.Signs(place))
	g.Engraver.Signature(buf, sign, at, down, x, staffY, ink)
}
