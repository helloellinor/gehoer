package notation

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the ink of what is set on a staff lies, for those who have
// something else to place there. All is in the staff's own measures
// (Staff.ToCanvas), and worked out from the font's own boxes: nothing is
// drawn.

// GlyphBox is the box round a glyph with its origin at (x, baselineY), as
// Glyph draws it. It is empty for a glyph the font does not have.
func (e *Engraver) GlyphBox(name string, x, baselineY float32) rl.Rectangle {
	g, ok := e.MusicFont.GetGlyph(name)
	if !ok {
		return rl.Rectangle{}
	}
	b := g.BBox
	return rl.NewRectangle(x+ss(b.SW[0]), baselineY-ss(b.NE[1]),
		ss(b.Width()), ss(b.NE[1]-b.SW[1]))
}

// ClefBox is the box round a clef, as Clef draws it.
func (e *Engraver) ClefBox(name string, x, y float32) rl.Rectangle {
	return e.GlyphBox(name, x, PosY(y, clefLine(name)))
}

// NoteBoxes are the boxes round a note, as Notes draws it with the head
// given: the head with its ledger lines, and the accidental. A note that is
// hidden has none.
func (e *Engraver) NoteBoxes(head string, n Note, y float32) []rl.Rectangle {
	if n.Hidden {
		return nil
	}
	noteY := PosY(y, n.Pos)
	box := e.GlyphBox(head, n.X, noteY)
	if Ledgered(n.Pos) {
		ext := ss(e.MusicFont.EngravingDefaults.LegerLineExtension)
		box.X -= ext
		box.Width += 2 * ext
		// the ledger lines reach from the head to the staff
		top, bottom := box.Y, box.Y+box.Height
		if n.Pos < 0 {
			top = min(top, PosY(y, 0))
		} else {
			bottom = max(bottom, PosY(y, 8))
		}
		box.Y, box.Height = top, bottom-top
	}
	out := []rl.Rectangle{box}
	if name := accidentalGlyph(n.Accidental); name != "" {
		x := n.X - e.GlyphWidth(name) - ss(0.3) - n.Shift
		out = append(out, e.GlyphBox(name, x, noteY))
	}
	return out
}

// Ledgered reports whether a note in position pos stands on ledger lines.
func Ledgered(pos int) bool { return pos <= -2 || pos >= 10 }

// LedgerAir is the least air after a head on ledger lines that keeps them
// clear of what comes next: of its ledger lines too, if both have them.
func (e *Engraver) LedgerAir(both bool) float32 {
	air := ss(e.MusicFont.EngravingDefaults.LegerLineExtension)
	if both {
		air *= 2
	}
	return air + ss(0.1)
}

// SignatureBoxes are the boxes round the signs of a key signature, as
// Signature draws it.
func (e *Engraver) SignatureBoxes(accidental string, at []int, down int,
	x, y float32) []rl.Rectangle {
	name := accidentalGlyph(accidental)
	step := e.GlyphWidth(name) + StaffSpacesToPixels(0.2)
	var out []rl.Rectangle
	for i, pos := range at {
		out = append(out, e.GlyphBox(name, x+float32(i)*step,
			PosY(y, pos-down)))
	}
	return out
}

// LinesOnCanvas is where the five lines stand on the canvas, of a staff
// width long.
func (s Staff) LinesOnCanvas(width float32) rl.Rectangle {
	high := StaffSpacesToPixels(4)
	return s.ToCanvas(rl.NewRectangle(s.X, s.Y-high, width, high))
}
