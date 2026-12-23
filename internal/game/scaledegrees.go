package game

import (
	"gehoer/internal/quiz"
	"gehoer/internal/run"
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
