package staff

import (
	"slices"

	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/notation"
	"gehoer/internal/quiz"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// What lights up as it sounds: the notes of the difference after a wrong
// answer, and the way home after a degree.

// lightCompared gives the notes that sound now in the comparison a glow,
// each in its own colour: the right ones green, yours red, the black root
// grey.
func (v View) lightCompared(notes []notation.Note) {
	if v.Compare == nil || len(v.Yours) == 0 {
		return
	}
	right := v.Round.InOrder(v.Question.Tones)
	yours := v.Round.InOrder(v.Yours)
	for _, part := range v.Compare {
		tones := right
		if part.Yours {
			tones = yours
		}
		for i := part.First; i < len(tones); i++ {
			at := part.At
			if !v.together() {
				at += float64(i-part.First) * v.Traits.ToneGap
			}
			since := v.Now - at
			if since < 0 || since > quiz.RingTime {
				continue
			}
			// a quick rise, then it fades as the tone dies away
			v.light(notes, tones[i], i, float32(min(since/0.06, 1)*
				(1-since/quiz.RingTime)))
		}
	}
}

// light gives the note of tone t in column i a glow of strength a, 0 to 1.
// In a chord all the notes stand in one column, and the tone alone tells
// which it is.
func (v View) light(notes []notation.Note, t gamut.Tone, i int, a float32) {
	pos := v.pos(t)
	for j, n := range notes {
		if n.Pos != pos || n.Midi != t.Midi ||
			!v.together() && n.Column != i {
			continue
		}
		// the glow is the note's own colour: green, red, or for the
		// black root a grey shade
		c := n.Color
		if n.Given {
			c = look.SoftInk
		}
		c.A = uint8(200 * a)
		notes[j].Glow = notation.Glow{Color: c, Size: 1.3}
	}
}

// addWayHome puts the tones of the way home under the notes, flashed over
// the column of the tone asked, at x, as they sound: stepping up or down to
// the tonic, in gold, neutral, for they only show the way.
func (v View) addWayHome(notes []notation.Note,
	x, headWidth float32) []notation.Note {
	for _, w := range v.wayNow() {
		// red and green, wrong and right, always win: where the way
		// passes a note of the answer, that note stays as it is
		if slices.ContainsFunc(notes, func(n notation.Note) bool {
			return n.Column == 1 && !n.Hidden &&
				n.Midi == w.tone.Midi
		}) {
			continue
		}
		// in the gold of the key that plays it: lighter for a tone
		// above the keys, darker for one below
		k := v.Keys.Shade(w.tone.Midi).Gold()
		n := v.note(w.tone)
		n.Column = 1
		n.Color = rl.Color{R: k.R, G: k.G, B: k.B,
			A: uint8(255 * w.alpha)}
		n.Glow = wayGlow(n.Color, w.glow)
		// drawn first, under the notes of the answer: red and green on
		// top
		notes = append(notation.SetColumn([]notation.Note{n}, x,
			headWidth), notes...)
	}
	return notes
}

// wayStep is a tone of the way home on the staff now, how much of it
// shows, 0 to 1, and how bright its glow is.
type wayStep struct {
	tone  gamut.Tone
	alpha float32
	glow  float32
}

// wayNow are the tones of the way home showing now on the staff: each
// fades in as it sounds and out as the next fades in, the last a moment
// later, so the note steps softly up or down to the tonic; each glows as
// it is struck and the glow dies away.
func (v View) wayNow() []wayStep {
	const in, out, overlap = 0.08, 0.25, 0.12
	way := v.Question.Way
	var shown []wayStep
	for i, w := range way {
		end := w.At + quiz.WayGap + 0.6
		if i+1 < len(way) && way[i+1].At > w.At {
			end = way[i+1].At + overlap
		}
		since := v.Now - w.At
		if since < 0 || v.Now > end {
			continue
		}
		a := min(since/in, 1) * min((end-v.Now)/out, 1)
		glow := min(since/0.06, 1) *
			max(0, 1-since/(quiz.WayGap*1.6))
		shown = append(shown, wayStep{tone: w.Tone,
			alpha: float32(a), glow: float32(glow)})
	}
	return shown
}

// wayGlow is the halo of a note of the way home, in its colour c: there as
// long as the note shows, and brighter as it is struck (strike, 0 to 1).
// The halo of the lightest gold (a tone above the keys) is the deep gold,
// so the light note reads.
func wayGlow(c rl.Color, strike float32) notation.Glow {
	glow := rl.NewColor(c.R, c.G, c.B, 255)
	if glow == look.StarLight {
		glow = look.StarDeep
	}
	shown := float32(c.A) / 255
	glow.A = uint8(min(255, 255*shown*(0.45+0.4*strike)))
	return notation.Glow{Color: glow, Size: 1.2 + 0.4*strike}
}
