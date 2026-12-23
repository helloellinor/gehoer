package quiz

import "gehoer/internal/drill"

// Right sounds what was heard once more after a right answer, from at. An
// interval's two tones sound together. The name, if it is to be said,
// comes as soon as the praise has been. A shape that was read has not
// sounded before, and is played as it would have been asked.
func (s *shape) Right(h Host, r Round, q *Question, named bool,
	at float64) {
	switch {
	case s.silent:
		s.play(h, r, q.Tones, h.Now()+lead)
	case s.kind == drill.KindInterval:
		for _, t := range q.Tones {
			h.Load(t.Midi)
			h.Sound(Strike{At: at, Midi: t.Midi})
		}
	}
	if named {
		h.SayNext(r.shape(s.kind, q.Choice).Name)
	}
}

// Again plays the shape again and names it as it plays, a word to a tone.
func (s *shape) Again(h Host, r Round, q *Question) {
	s.play(h, r, q.Tones, h.Now())
	h.SayName(Naming{Name: r.shape(s.kind, q.Choice).Name,
		Tones: q.Tones, At: h.Now() + lead, Right: true})
}

// Right lets the tone go home to the tonic, each step named as it sounds:
// no name is said whole.
func (*degree) Right(h Host, _ Round, q *Question, _ bool, at float64) {
	wayHome(h, q, q.Tones[1], at, true)
}

// Again lets the tone go home again.
func (*degree) Again(h Host, _ Round, q *Question) {
	wayHome(h, q, q.Tones[1], h.Now()+lead, true)
}

// Right names the key as its tonic chord sounds.
func (c *circle) Right(h Host, r Round, q *Question, _ bool,
	at float64) {
	c.nameKey(h, r, q, at)
}

// Again sounds the two cadences again, and names the key after them.
func (c *circle) Again(h Host, r Round, q *Question) {
	c.Ask(h, r, q, h.Now())
	c.nameKey(h, r, q, h.Now()+lead+circleLen+ChordGap)
}

// nameKey says and shows the name of the question's key as its tonic
// chord sounds.
func (c *circle) nameKey(h Host, r Round, q *Question, at float64) {
	tonic, minor := c.key(r, q, q.Choice)
	third := 4
	if minor {
		third = 3
	}
	high := h.HighKey()
	for _, m := range [...]int{tonic - 12, tonic, tonic + third,
		tonic + 7} {
		for m > high {
			m -= 12
		}
		h.Load(m)
		h.Sound(Strike{At: at, Midi: m, Show: true, Low: m < tonic})
	}
	name, _ := c.Label(h, r, q, q.Choice)
	h.SayName(Naming{Name: name, Tones: q.Tones, At: at, Right: true})
}
