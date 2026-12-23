package game

import (
	"math"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/notation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The band on the exercise's staff. The tones not yet shown are marked by
// a band that covers every height a note can land on, so its placement
// gives nothing away. It fits round the notes it covers, with their
// sharps and flats: the same room on both sides, centred on them, never
// cutting one off. It grows and shrinks smoothly when what it covers
// changes.

// staffRoom is how long the exercise's staff is, and on a phone the area
// it fills.
func (g *Game) staffRoom() (width float32, area rl.Rectangle) {
	width = g.staffWidth()
	if look.Touch {
		l := g.phoneLayoutNow()
		width += l.StaffSnap // its end on a key's line (snapStaffEnd)
		area = l.Staff
	}
	return width, area
}

// wholeNote is the head every note of the exercise has.
const wholeNote = "noteheadWhole"

// notesFrom sets the question's notes on a staff that begins at staffX;
// firstX is the left edge of the first head.
func (g *Game) notesFrom(staffX float32) (notes []staffNote,
	firstX, headWidth float32) {
	spacing := [...]float32{130, 92, 64, 130}[g.kind]
	firstX = staffX + 170 // room for the clef
	if g.style == drill.StyleTogether {
		firstX = staffX + 250
	}
	headWidth = g.Engraver.GlyphWidth(wholeNote)
	return g.staffNotes(firstX, spacing, headWidth), firstX, headWidth
}

// signsAsked reports whether the question is the key's signature alone:
// then no notes stand on the staff, and no band.
func (g *Game) signsAsked() bool {
	return g.circle() && g.signs() && !g.answered
}

// slideBand moves the band's edges a frame nearer to where they belong
// (bandEnds), and notes where on the canvas it then lies: the piano
// keeps under it (pianoRect).
func (g *Game) slideBand() {
	if g.signsAsked() {
		return
	}
	sb := g.staffBlockAt(g.staffRoom())
	lo, hi := g.bandEnds(sb.x)
	g.bandL += (lo - g.bandL) * glide(12)
	g.bandR += (hi - g.bandR) * glide(12)
	if g.bandL == 0 && g.bandR == 0 ||
		math.Abs(float64(g.bandL-lo)) > 400 {
		// the first frame: no sliding in from nothing
		g.bandL, g.bandR = lo, hi
	}
	g.bandCanvas = sb.toCanvas(g.bandRect(sb.y))
}

// bandEnds is where the band is to begin and end, on a staff that begins
// at staffX.
//
// Before the answer it has one size whatever it hides: the smallest,
// round the heads alone, as if no hidden note had a sign before it nor a
// chord a second in it, so the band's width gives nothing away. Once
// answered it grows to fit what it covers.
func (g *Game) bandEnds(staffX float32) (left, right float32) {
	together := g.style == drill.StyleTogether
	notes, firstX, headWidth := g.notesFrom(staffX)
	pad := notation.StaffSpacesToPixels(0.6)
	// ledger lines reach out past the head
	ext := notation.StaffSpacesToPixels(0.4)
	lo, hi := float32(math.Inf(1)), float32(math.Inf(-1))
	for _, n := range notes {
		if n.first && !together {
			continue // the first tone is not hidden
		}
		if !g.revealed() && !g.shown() {
			x := n.x
			if together {
				// the heads' own column, not one moved aside
				// for a second
				x = firstX
			}
			lo, hi = min(lo, x-ext), max(hi, x+headWidth+ext)
			continue
		}
		lo, hi = min(lo, n.x-ext), max(hi, n.x+headWidth+ext)
		sign := gamut.Tone{Accidental: n.accidental()}
		if w := g.accidentalWidth(sign); w > 0 {
			lo, hi = min(lo, n.x-w-n.shift), max(hi, n.x)
		}
	}
	return lo - pad, hi + pad
}

// bandRect is the band as it is drawn now, on a staff whose bottom line
// is at staffY.
func (g *Game) bandRect(staffY float32) rl.Rectangle {
	band := staffBand(g.bandL, g.bandR, staffY)
	if look.Touch && !look.Portrait() {
		// lying down, the band reaches as far up and down as the answer
		// panel beside it: the same gap to the header and to the dock
		l := g.phoneLayoutNow()
		zoom := l.Staff.Height /
			(layout.StaffBlockBottom - layout.StaffBlockTop)
		mid := l.Staff.Y + l.Staff.Height/2
		top := layout.StaffBlockMid + (l.Panel.Y-mid)/zoom
		bottom := layout.StaffBlockMid +
			(l.Panel.Y+l.Panel.Height-mid)/zoom
		band.Y, band.Height = top, bottom-top
	}
	return band
}
