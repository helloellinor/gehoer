package game

import (
	"os"

	"gehoer/engraver"
	"gehoer/renderer"
	"gehoer/units"
)

// Framlegg (Sak 147), drawn only with GEHOER_FRAMLEGG_FORTEIKN=1: the
// key signature stands on the stave in the circle's lessons. Before
// the answer it is the home key's; answered, the new key's, so the
// step round the circle is seen as a sharp or a flat more or less.

var framleggForteikn = os.Getenv("GEHOER_FRAMLEGG_FORTEIKN") != ""

// GEHOER_FRAMLEGG_FORTEIKN=spør: the question is the signature alone;
// no notes stand on the stave, and the key is found on the circle.
var framleggSpor = os.Getenv("GEHOER_FRAMLEGG_FORTEIKN") == "spør"

// framleggLessons is the circle's lessons as proposed: heard and read
// by turns, a sign more for each step out from C.
func framleggLessons(old []Lesson) []Lesson {
	titles := []string{"G og F: høyr eitt steg kvar veg",
		"Les: eitt kryss og éin b", "C og parallellen a-moll",
		"Høyr: G, F og a-moll", "Les: to kryss og to b",
		"Høyr: mollnaboane a, e og d", "Les: tri kryss og tri b",
		"Høyr: alle naboane til C", "Les: heile sirkelen",
		"Høyr: naboane i fleire toneartar"}
	var out []Lesson
	for i, t := range titles {
		l := old[i*len(old)/len(titles)]
		l.Title = t
		out = append(out, l)
	}
	return out
}

// PreviewCircleList opens the circle's lesson list.
func (g *Game) PreviewCircleList() {
	for p, prog := range g.programs {
		if prog.Circle {
			g.program = p
		}
	}
	for i, gr := range g.groups {
		if gr.Circle {
			g.group = i
		}
	}
	g.screen = screenProgram
}

// Where the sharps and the flats of a signature stand in the G clef,
// in their order: staff positions from the bottom line.
var (
	sharpPos = [...]int{8, 5, 9, 6, 3, 7, 4}
	flatPos  = [...]int{4, 7, 3, 6, 2, 5, 1}
)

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
	if g.answered || framleggSpor {
		place, _ = g.circlePlace(g.lesson.Choices[g.q.choice])
	}
	n, name, at := circleSigns(place), "accidentalSharp", sharpPos
	if n < 0 {
		n, name, at = -n, "accidentalFlat", flatPos
	}
	step := g.engraver.GlyphWidth(name) + units.StaffSpacesToPixels(0.2)
	for i := 0; i < n; i++ {
		pos := at[i]
		if g.bass() {
			pos -= 2 // the F clef: every sign a line lower
		}
		g.engraver.Glyph(buf, name, x+float32(i)*step,
			engraver.PosY(staffY, pos), ink)
	}
}
