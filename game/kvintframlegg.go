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
	if g.answered {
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
