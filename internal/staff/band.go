package staff

import (
	"math"

	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/notation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Band is the band on the staff that covers the tones not yet shown. It
// covers every height a note can land on, so its placement gives nothing
// away. It fits round the notes it covers, with their sharps and flats: the
// same room on both sides, centred on them, never cutting one off. It grows
// and shrinks smoothly when what it covers changes.
type Band struct {
	// left and right are its edges as drawn, sliding, in the staff's own
	// measures
	left, right float32
	// Canvas is where it lies on the canvas: the piano keeps under it, and
	// a star won flies from it.
	Canvas rl.Rectangle
	// Foot is how far down any band may reach on the canvas: under a long
	// question it ends sooner, for the words to stand there.
	Foot float32
}

// farOff is a place no band is ever at.
const farOff = -1e4

// Jump has the next Slide put the band in its place at once, as on the
// first frame.
func (b *Band) Jump() { b.left, b.right = farOff, farOff }

// Slide moves the band's edges nearer to where they belong, by share of
// the way that is left, 0 to 1.
func (b *Band) Slide(v View, share float32) {
	if v.signsAsked() {
		return
	}
	at := notation.PlaceStaff(v.Length, v.Room)
	left, right := v.bandEnds(at.X)
	b.left += (left - b.left) * share
	b.right += (right - b.right) * share
	if b.left == 0 && b.right == 0 ||
		math.Abs(float64(b.left-left)) > 400 {
		// the first frame: no sliding in from nothing
		b.left, b.right = left, right
	}
	b.Canvas = at.ToCanvas(v.bandRect(*b, at.Y))
	all := at.ToCanvas(v.tallBand(*b, at.Y))
	b.Foot = all.Y + all.Height
}

// bandEnds is where the band is to begin and end, on a staff that begins
// at staffX.
//
// Before the answer it has one size whatever it hides: the smallest,
// round the heads alone, as if no hidden note had a sign before it nor a
// chord a second in it, so the band's width gives nothing away. Once
// answered it grows to fit what it covers.
func (v View) bandEnds(staffX float32) (left, right float32) {
	notes, firstX, headWidth := v.notes(staffX)
	band := notation.NewBand()
	for _, n := range notes {
		if n.Given && !v.together() {
			continue // the first tone is not hidden
		}
		if !v.Revealed && !v.Round.Shown {
			x := n.X
			if v.together() {
				// the heads' own column, not one moved aside
				// for a second
				x = firstX
			}
			band.CoverHead(x, headWidth)
			continue
		}
		v.Engraver.Cover(&band, n, headWidth)
	}
	left, right = band.Ends()
	if v.WordsEnd > 0 && v.columns() == 2 && !v.together() {
		// it leaves the words that flash their room (layout's
		// words.go), with less air before a sign, but some
		end := notation.PlaceStaff(v.Length, v.Room).
			FromCanvas(v.WordsEnd)
		left = max(left, min(end,
			left+notation.StaffSpacesToPixels(0.5)))
	}
	return left, right
}

// bandRect is the band b as it is drawn now, on a staff whose bottom line
// is at staffY.
func (v View) bandRect(b Band, staffY float32) rl.Rectangle {
	band := v.tallBand(b, staffY)
	if !v.WordsBeside && !v.together() && len(v.Question.Tones) > 2 {
		// nearly as long as the staff: it ends over the words that
		// flash under it (layout's words.go)
		band.Height = staffY + layout.ColumnFoot - band.Y
	}
	return band
}

// tallBand is the band as tall as there is room for.
func (v View) tallBand(b Band, staffY float32) rl.Rectangle {
	band := notation.BandRect(b.left, b.right, staffY)
	if look.Touch && !look.Portrait() {
		// lying down, the band reaches as far up and down as the answer
		// panel beside it: the same gap to the header and to the dock
		zoom := v.Room.Height /
			(notation.BlockBottom - notation.BlockTop)
		mid := v.Room.Y + v.Room.Height/2
		top := notation.BlockMid + (v.Panel.Y-mid)/zoom
		bottom := notation.BlockMid +
			(v.Panel.Y+v.Panel.Height-mid)/zoom
		band.Y, band.Height = top, bottom-top
	}
	return band
}
