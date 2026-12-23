package quiz

import (
	"math/rand"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
)

// spans are how many roots a shape may stand on: so many white keys, from
// the C the clef has nearest the middle.
var spans = [...]int{
	drill.KindInterval: 7,
	drill.KindChord:    6,
	drill.KindScale:    5,
}

// degreeRoots are the tonics of a lesson that moves the key: the white
// keys c, d, e, f, g and a. None of the six keys has a double sharp or
// flat.
const degreeRoots = 6

// Spell writes the shape on the root given, or on one drawn, until its
// spelling needs no double sharp or flat. A tone that falls off the
// piano's keys is fine: its key is lit lighter above and darker below, and
// the answer does not ask for the octave. Holding every shape on the keys
// made the root C for every wide interval on an upright phone (Sak 30,
// 2026-12-10).
func (s *shape) Spell(h Host, r Round, choice, root int) Question {
	sh := r.shape(s.kind, choice)
	if root >= 0 {
		tones, _ := gamut.Spell(sh, root)
		return s.turned(r, choice, tones)
	}
	first, n := h.Roots(sh, spans[s.kind])
	for range 80 {
		tones, simple := gamut.Spell(sh, first+rand.Intn(n))
		if simple {
			return s.turned(r, choice, tones)
		}
	}
	// no simple spelling at all: the first root
	tones, _ := gamut.Spell(sh, first)
	return Question{Choice: choice, Tones: tones, Root: first}
}

// turned is the question of tones written from their root up. In a lesson
// of inversions a chord is turned: the first, the second or, with a
// seventh, the third inversion, never root position.
func (s *shape) turned(r Round, choice int, tones []gamut.Tone) Question {
	q := Question{Choice: choice, Tones: tones, Root: tones[0].Diatonic}
	if r.Inverted && s.kind == drill.KindChord {
		q.Inversion = 1 + rand.Intn(len(tones)-1)
		q.Tones = gamut.Invert(tones, q.Inversion)
	}
	return q
}

// Spell draws the key: C major, or one of six in a lesson that moves it.
// The root given is passed over.
func (d *degree) Spell(_ Host, r Round, choice, _ int) Question {
	q := Question{Choice: choice, Root: r.middleC()}
	if r.Keys {
		q.Root += rand.Intn(degreeRoots)
	}
	q.Tones = d.Tones(r, &q, choice)
	return q
}
