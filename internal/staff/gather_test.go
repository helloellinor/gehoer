package staff

import (
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/kit"
	"gehoer/internal/layout"
	"gehoer/internal/notation"
	"gehoer/internal/quiz"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// leland is an engraver with the measures of the game's own music font, and
// no signs to draw, so it needs no window.
func leland() *notation.Engraver {
	box := func(x, down, up float64) *notation.Glyph {
		return &notation.Glyph{BBox: notation.GlyphBBox{
			SW: [2]float64{0, down}, NE: [2]float64{x, up}}}
	}
	return notation.NewEngraver(&notation.MusicFont{
		EngravingDefaults: &notation.EngravingDefaults{
			LegerLineExtension: 0.33},
		GlyphMap: map[string]*notation.Glyph{
			notation.WholeNote: box(1.492, -0.536, 0.544),
			"accidentalSharp":  box(0.976, -1.332, 1.336)}})
}

// A phone's staff lying down ends on a key, and may be a good deal shorter
// than its length. However short, eight notes stand on it, and one with
// ledger lines keeps clear of the sharp of the next. Chords in one column
// stay where they are.
func TestGather(t *testing.T) {
	const notes = 8
	// down from two ledger lines over the staff, each with a sharp
	tones := make([]gamut.Tone, notes)
	for i := range tones {
		tones[i] = gamut.Tone{Diatonic: gamut.MiddleC + 7 + i,
			Midi: 72 + 2*i, Accidental: "sharp"}
	}
	full := float32(layout.StaffLead + notes*64)
	for short := float32(0); short <= 75; short++ {
		v := View{Kit: &kit.Kit{Engraver: leland()},
			Length:   full - short,
			Question: quiz.Question{Tones: tones},
			Round:    quiz.Round{Style: drill.StyleDown},
			Traits:   quiz.Traits{NoteGap: 64}}
		v.Gather(notes)
		if short == 0 && (v.Inset != 0 || v.Traits.NoteGap != 64) {
			t.Errorf("a whole staff: %v in, %v apart", v.Inset,
				v.Traits.NoteGap)
		}
		var before []rl.Rectangle
		for i, n := range v.Notes(0) {
			n.Hidden = false
			boxes := v.Engraver.NoteBoxes(notation.WholeNote, n, 0)
			for _, b := range boxes {
				if b.X < notation.StaffSpacesToPixels(3.4) ||
					b.X+b.Width > v.Length {
					t.Errorf("%v short: note %d at %v",
						short, i, b)
				}
				for _, a := range before {
					if rl.CheckCollisionRecs(a, b) {
						t.Errorf("%v short: note %d "+
							"touches the one "+
							"before: %v, %v",
							short, i, a, b)
					}
				}
			}
			before = boxes
		}
		v.Inset, v.Round.Style = 0, drill.StyleTogether
		if v.Gather(notes); v.Inset != 0 {
			t.Errorf("%v short: a chord moves by %v", short, v.Inset)
		}
	}
}
