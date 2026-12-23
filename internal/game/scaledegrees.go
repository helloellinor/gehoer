package game

import (
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Tonetrinn: the degrees of a key heard by their function. A cadence
// (I–IV–V–I) sets the key, then one tone sounds alone; the answer is its
// name in the key, on a button or on the piano. Then the tone goes step by
// step to the tonic, each tone named: 2, 3 and 4 down to 1, 5, 6 and 7 up
// to the 1 above. The tonic is written on the staff as the first note, the
// tone asked for is hidden till the answer, as with an interval.
//
// The shapes of kindDegree are the seven degrees of the major scale, each
// a tonic and the degree above it (steps and semitones), so gamut.Spell
// spells them in the key. The question's first tone is the tonic, its
// second the degree; only the second is played after the cadence.

// nameButtons names the buttons of a degree in the question's own key,
// and on the circle moves them to that key's places.
func (g *Game) nameButtons() {
	for i := range g.buttons {
		g.buttons[i].Label = g.choiceLabel(i)
	}
	if g.circle() {
		g.placeCircle(g.buttons)
	}
}

// choiceLabel is what answer button i says: the shape's name, or of a
// degree the name of its note in the question's key.
func (g *Game) choiceLabel(i int) string {
	text, _ := g.asks.Label(g.host(), g.round(), &g.q, i)
	return text
}

// heldOver is how long a key of the cadence stays down: past the next
// chord when that one has a tone on the same key, so the ghost holds it
// over (light ties it) and it does not come up for a moment between.
func (g *Game) heldOver(ev run.Event, down float64) float64 {
	lo := g.pianoRange().Lo
	key := func(m int) int { return ((m-lo)%12 + 12) % 12 }
	for _, e := range g.Timeline.Events {
		if e.Show && e.At > ev.At+0.01 &&
			e.At < ev.At+quiz.ChordGap+0.05 &&
			key(e.Midi) == key(ev.Midi) {
			return max(down, e.At+0.1)
		}
	}
	return down
}

// keyGold is the gold a key is lit in for a tone: as light (light): plain
// on the keys, lighter for a tone above them, darker for one below. The
// way home on the staff takes it, as the key that plays it.
func (g *Game) keyGold(midi int) rl.Color {
	return shadeGold(g.pianoRange().Shade(midi))
}

// wayShown is a tone of the way home on the staff now, and how much of it
// shows, 0 to 1, and how bright its glow is.
type wayShown struct {
	t     gamut.Tone
	alpha float32
	glow  float32
}

// wayNow are the tones of the way home showing now on the staff: each
// fades in as it sounds and out as the next fades in, the last a moment
// later, so the note steps softly up or down to the tonic; each glows as
// it is struck and the glow dies away.
func (g *Game) wayNow(now float64) []wayShown {
	const in, out, overlap = 0.08, 0.25, 0.12
	var shown []wayShown
	for i, w := range g.q.Way {
		end := w.At + quiz.WayGap + 0.6
		if i+1 < len(g.q.Way) && g.q.Way[i+1].At > w.At {
			end = g.q.Way[i+1].At + overlap
		}
		since := now - w.At
		if since < 0 || now > end {
			continue
		}
		a := min(since/in, 1) * min((end-now)/out, 1)
		glow := min(since/0.06, 1) *
			max(0, 1-since/(quiz.WayGap*1.6))
		shown = append(shown, wayShown{t: w.Tone,
			alpha: float32(a), glow: float32(glow)})
	}
	return shown
}

// PreviewDegree opens the last degree lesson (the key moving), asked and
// not yet answered; answered, a wrong answer. Kvintsirkel, which is of
// the same kind, has its own (PreviewCircle).
func (g *Game) PreviewDegree(answered bool) {
	for p, prog := range g.Programs {
		if prog.Kind == drill.KindDegree && !prog.Circle {
			g.startLesson(p, len(prog.Lessons)-1)
			break
		}
	}
	g.unlockAt = 0
	if answered {
		g.answer((g.q.Choice + 1) % len(g.lesson.Choices))
	}
}

// PreviewDegreeWay answers the degree lesson right and shows the way home
// at its second tone.
func (g *Game) PreviewDegreeWay() {
	g.PreviewDegree(false)
	g.askOn(3, -1) // the 4: three steps down to the 1
	g.unlockAt = 0
	g.answer(g.q.Choice)
	if len(g.q.Way) > 1 {
		d := look.Seconds() - g.q.Way[1].At - 0.05
		for i := range g.q.Way {
			g.q.Way[i].At += d
		}
	}
}
