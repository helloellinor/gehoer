package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/engraver"
	"gehoer/internal/look"
	"gehoer/internal/renderer"
	"gehoer/internal/units"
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

// Where the sharps and the flats of a signature stand in the G clef,
// in their order: staff positions from the bottom line.
var (
	sharpPos = [...]int{8, 5, 9, 6, 3, 7, 4}
	flatPos  = [...]int{4, 7, 3, 6, 2, 5, 1}
)

// signs reports whether the lesson running is one of the circle's
// that are read (Program.Signs).
func (g *Game) signs() bool {
	return g.circle() && g.program >= 0 &&
		g.Programs[g.program].Signs[g.lessonNo]
}

// circleSigns is how many signs the keys at place have: sharps as a
// number over nought, flats under it. C, at the top, has none.
func circleSigns(place int) int {
	if place > 6 {
		return place - 12
	}
	return place
}

// drawSignature writes the signature of the circle's key now, from x.
func (g *Game) drawSignature(buf *renderer.CommandBuffer,
	x, staffY float32, ink renderer.Color) {
	place := g.circleHome()
	if g.answered || g.signs() {
		place, _ = g.circlePlace(g.lesson.Choices[g.q.choice])
	}
	g.drawSigns(buf, x, staffY, circleSigns(place), g.bass(), ink)
}

// drawSigns writes a signature of n signs from x: sharps over
// nought, flats under; bass is the F clef.
func (g *Game) drawSigns(buf *renderer.CommandBuffer, x, staffY float32,
	n int, bass bool, ink renderer.Color) {
	name, at := "accidentalSharp", sharpPos
	if n < 0 {
		n, name, at = -n, "accidentalFlat", flatPos
	}
	step := g.Engraver.GlyphWidth(name) + units.StaffSpacesToPixels(0.2)
	for i := 0; i < n; i++ {
		pos := at[i]
		if bass {
			pos -= 2 // the F clef: every sign a line lower
		}
		g.Engraver.Glyph(buf, name, x+float32(i)*step,
			engraver.PosY(staffY, pos), ink)
	}
}

// PreviewCircleList opens the circle's lesson list.
func (g *Game) PreviewCircleList() {
	for p, prog := range g.Programs {
		if prog.Circle {
			g.program = p
		}
	}
	for i, gr := range g.Groups {
		if gr.Circle {
			g.Group = i
		}
	}
	g.Screen = commons.ScreenProgram
}

// PreviewCircleCompare opens a wrong answer on the circle while the
// difference is played: part 0 your key sounds, part 1 the right one.
func (g *Game) PreviewCircleCompare(part int) {
	g.PreviewCircle(true)
	g.startCompare()
	now := look.Seconds()
	g.compare[0].at, g.compare[1].at = now-1, now+10
	if part == 1 {
		g.compare[0].at, g.compare[1].at = now-20, now-1
	}
	g.compareEnd = now + 20
}

// PreviewCircleSigns opens the first circle lesson that is read.
func (g *Game) PreviewCircleSigns() {
	for p, prog := range g.Programs {
		for n := range prog.Lessons {
			if prog.Circle && prog.Signs[n] {
				g.startLesson(p, n)
				g.unlockAt = 0
				return
			}
		}
	}
}
