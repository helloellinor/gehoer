package staff

import (
	"gehoer/internal/gamut"
	"gehoer/internal/notation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Boxes is where the ink of what is now seen on the staff lies on the
// canvas: the clef and the signature, the notes with their ledger lines and
// accidentals, and in the bonus round the star and what is typed. A hidden
// note is left out, so whoever keeps clear of them gives nothing away. Where
// yours and the right ones take turns both are in: words stand still while
// the notes come and go.
func (v View) Boxes() []rl.Rectangle {
	e := v.Engraver
	at := notation.PlaceStaff(v.Length, v.Room)
	clef := v.clef()
	out := []rl.Rectangle{e.ClefBox(clef, at.ClefX, at.Y)}
	if v.Traits.Signature {
		sign, places := gamut.KeySignature(gamut.Signs(v.SignPlace))
		out = append(out, e.SignatureBoxes(sign, places, v.signsDown(),
			v.signatureX(at.ClefX), at.Y)...)
	}
	if !v.signsAsked() {
		notes := v.Notes(at.X)
		if v.Turn != SideBySide {
			notes = append(notes, v.other().Notes(at.X)...)
		}
		for _, n := range notes {
			out = append(out, e.NoteBoxes(notation.WholeNote, n,
				at.Y)...)
		}
	}
	for i := range out {
		out[i] = at.ToCanvas(out[i])
	}
	if v.Naming {
		star, typed := v.NamingBoxes()
		out = append(out, star)
		if v.Typed != "" {
			out = append(out, typed)
		}
	}
	return out
}

// NamingBoxes are where the bonus round has its star on the canvas, and
// where a name stands when one is typed, once the band has slid to its
// place.
func (v View) NamingBoxes() (star, typed rl.Rectangle) {
	at := notation.PlaceStaff(v.Length, v.Room)
	var b Band
	b.left, b.right = v.bandEnds(at.X)
	r := v.bandRect(b, at.Y)
	star = rl.NewRectangle(r.X+r.Width/2-starSize,
		r.Y+starDown-starSize, 2*starSize, 2*starSize)
	typed = rl.NewRectangle(r.X, r.Y+r.Height-nameSize-nameUp, r.Width,
		nameSize)
	return at.ToCanvas(star), at.ToCanvas(typed)
}
