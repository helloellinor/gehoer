// Package staff draws the staff of the question's screen: which notes stand
// on it, when they are shown, in which colours, and the band over those
// that are still hidden.
//
// How a note or a staff is set is in internal/notation, which every screen
// with notes uses. Here is what a question makes of it: the first tone is
// given, the others come with the answer; a wrong answer stands in red
// beside the right one in green; a note glows as it sounds.
//
// It is given a View, and knows nothing else of the game. The one thing
// kept from frame to frame is the Band, since it slides.
package staff

import (
	"math"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/kit"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/notation"
	"gehoer/internal/piano"
	"gehoer/internal/quiz"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// View is what the staff shows: the question as it stands now. The game
// fills one each time it needs it, and nothing is kept.
type View struct {
	*kit.Kit // the engraver, and the font of the typed name

	Now float64 // the clock (look.Seconds)

	Question quiz.Question
	Round    quiz.Round
	Traits   quiz.Traits

	// Revealed: the question is answered, and no tone is left to name.
	Revealed bool
	// Yours are the tones of a wrong answer, in the order of
	// Question.Tones; none when it was right, or is not known yet.
	Yours []gamut.Tone
	// Compare are the parts of the difference being played: the notes
	// glow as they sound.
	Compare []quiz.Part

	// SignPlace is the key whose signature stands after the clef, by its
	// place on the circle of fifths (gamut.Signs). Only a kind with a
	// signature shows one (Traits.Signature).
	SignPlace int

	// Naming: the bonus round is on, and the hidden tone is to be named.
	// Typed is as much of its name as is typed, and Left the share of
	// the time left, 1 to 0.
	Naming bool
	Typed  string
	Left   float32

	// Where it stands. Width needs none of these: the layout asks for the
	// width before it can tell them.

	// Least is the shortest the staff is drawn, whatever is asked: on
	// the Mac what the longest question of the run needs, so that it has
	// one length from the first to the last; else 0.
	Least float32
	// Inset is how much farther in on the staff the notes stand than they
	// would on one of their own length; 0 on a phone.
	Inset float32
	// Length is how long the staff is drawn: Width, or a little more, to
	// end on the line of a key.
	Length float32
	// Room is the room the staff stands in, with its notes high and low.
	Room rl.Rectangle
	// Panel is the panel beside the staff on a phone lying down: the
	// band is as tall.
	Panel rl.Rectangle
	// WordsEnd is where on the canvas the room under the staff for the
	// words that flash ends; 0 where they have another.
	WordsEnd float32
	// WordsBeside is whether those words have their room at the left of
	// the staff: then nothing on it gives way for them.
	WordsBeside bool
	// Keys are the tones on the piano: a note of the way home has the
	// gold of the key that plays it.
	Keys piano.Range
}

// Width is how long the staff has to be: room for the clef and the notes.
// Where it keeps its length (spread.go), your tones make it longer only if
// they have no room on it however near they stand.
func (v View) Width() float32 {
	width := max(layout.PageStaffW, v.Least)
	if v.together() {
		return width
	}
	// a wrong answer may have more tones than the right one
	notes := float32(max(len(v.Question.Tones), len(v.Yours)))
	asked := layout.StaffLead + notes*v.Traits.NoteGap
	if len(v.Yours) > 0 && v.Engraver != nil {
		return max(width, asked, v.leastLength())
	}
	return max(width, asked+v.besideRoom())
}

// together reports whether the tones sound at once, and stand in one
// column.
func (v View) together() bool { return v.Round.Style == drill.StyleTogether }

// signsAsked reports whether the question is the key's signature alone:
// then no notes stand on the staff, and no band.
func (v View) signsAsked() bool {
	return v.Traits.SignatureRead && !v.Round.Answered
}

// Draw draws the staff with its notes, and the band b where it now is.
func (v View) Draw(b Band) {
	e, buf := v.Engraver, v.Buffer
	clef := v.clef()
	at := e.BeginStaff(buf, clef, v.Length, v.Room, nil)
	defer at.End()
	if v.Traits.Signature {
		// the key's signature after the clef
		v.drawSignature(v.signatureX(at.ClefX), at.Y)
		if v.signsAsked() {
			buf.Execute(v.Renderer)
			return
		}
	}

	// while the difference is played, each note glows in its colour as
	// it sounds
	notes := v.Notes(at.X)
	e.Notes(buf, notation.WholeNote, notes, at.Y)
	// the band is drawn first, so the staff lines and the first note lie
	// on top of it. It stays once the notes are shown: they lie on it
	band := v.bandRect(b, at.Y)
	notation.DrawBand(band, v.bandFill())
	headWidth := e.GlyphWidth(notation.WholeNote)
	for _, n := range notes {
		if n.Glow.Size > 0 {
			notation.DrawGlow(n, at.Y, headWidth, n.Glow)
		}
	}
	// the name of the hidden tone is not written in the band: it flashes
	// when the round ends
	buf.Execute(v.Renderer)
	if v.Naming {
		v.drawNaming(band)
	}
}

// clef is the glyph of the clef in use.
func (v View) clef() string {
	if v.Round.Bass {
		return "fClef"
	}
	return "gClef"
}

// signatureX is where the signature begins, after a clef at clefX.
func (v View) signatureX(clefX float32) float32 {
	return clefX + notation.StaffSpacesToPixels(0.6) +
		v.Engraver.GlyphWidth(v.clef())
}

// signsDown is how many positions lower than in the G clef the signs stand:
// in the F clef every sign is a line lower.
func (v View) signsDown() int {
	if v.Round.Bass {
		return 2
	}
	return 0
}

// bandFill is the band's colour. In the bonus round it is gold, and beats:
// the hidden note is asked for.
func (v View) bandFill() rl.Color {
	if !v.Naming {
		return look.Unknown
	}
	pulse := float32(0.5 + 0.5*math.Sin(v.Now*4))
	return rl.NewColor(look.Star.R, look.Star.G, look.Star.B,
		uint8(70+40*pulse))
}

const (
	// nameSize is the text size of the typed tone name.
	nameSize = 28
	// nameUp is how far over the band's foot the name stands.
	nameUp = 12
	// starSize is how large the star to win is, from its middle to its
	// points, and starDown how far its middle is under the band's top.
	starSize, starDown = 18, 26
)

// drawNaming draws the bonus round in the band: at the top a star, for
// there is one to win. The star is the time: it shrinks away, and with it
// the star to win. At the foot stands what is typed of the name, under the
// lowest ledger line a note can need. Nothing stands where the note will:
// the gold band is the question.
func (v View) drawNaming(band rl.Rectangle) {
	cx := band.X + band.Width/2
	if v.Left > 0 {
		material.DrawSugarStar(cx, band.Y+starDown, starSize*v.Left,
			true)
	}
	if v.Typed != "" {
		v.TextCentered(v.Typed, cx, band.Y+band.Height-nameSize-nameUp,
			nameSize, look.Ink)
	}
}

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

// drawSignature writes the signature from x, on a staff whose bottom line
// is at y.
func (v View) drawSignature(x, y float32) {
	sign, at := gamut.KeySignature(gamut.Signs(v.SignPlace))
	v.Engraver.Signature(v.Buffer, sign, at, v.signsDown(), x, y,
		look.StaffInk)
}
