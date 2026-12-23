package quiz

import "gehoer/internal/gamut"

// Part is one part of the comparison after a wrong answer: the right
// answer or the player's, sounded and named.
type Part struct {
	At    float64
	Name  string
	Yours bool // the player's answer, not the right one
	// First is the place of the tone that sounds at At: 0 for a shape,
	// and 1 for a degree or a key, where the home key's tonic before it
	// is written, but not played again
	First int
}

// Step is a tone of a degree's way home, and when it sounds.
type Step struct {
	Tone gamut.Tone
	At   float64
}

// Naming is a name to say as its tones sound, and to flash on the staff.
type Naming struct {
	Name  string
	Tones []gamut.Tone
	At    float64
	// Right: in the colour of a right answer, else in that of a wrong
	Right bool
	// Falling: said as one says what is so, the last word falling
	Falling bool
}

const (
	// RingTime is how long a shape is left to ring before the next.
	RingTime = 1.0
	// WayGap is from one tone of the way home to the next.
	WayGap = 0.5
)

// Compare sounds the right shape, then the one that was answered, then the
// right one again, all on the same root, so the difference can be heard.
func (s *shape) Compare(h Host, r Round, q *Question, chosen int,
	at float64) (parts []Part, end float64) {
	right := Naming{Name: r.shape(s.kind, q.Choice).Name,
		Tones: q.Tones, At: at, Right: true}
	yours := Naming{Name: r.shape(s.kind, chosen).Name,
		Tones: s.Tones(r, q, chosen)}
	// each shape is given its time to ring, and its name its time to be
	// said: a chord's or a scale's name, said whole as it starts, is
	// longer than the chord, and the next must not come over it
	span := func(n Naming) float64 {
		return max(s.Length(r, len(n.Tones))+RingTime,
			h.SayLength(n.Name)+0.4)
	}
	yours.At = right.At + span(right)
	// and the right one again, named again, falling at the end, as one
	// says what is so
	again := right
	again.At, again.Falling = yours.At+span(yours), true

	played := [...]Naming{right, yours, again}
	for _, n := range played {
		s.play(h, r, n.Tones, n.At)
	}
	for _, n := range played {
		h.SayName(n)
		parts = append(parts, Part{At: n.At, Name: n.Name,
			Yours: !n.Right})
	}
	end = again.At + span(again)
	// and when it has rung out, as long as between the shapes
	h.Agree(end)
	return parts, end
}

// Compare lets the tone you named go home, and then the right one.
func (d *degree) Compare(h Host, r Round, q *Question, chosen int,
	at float64) (parts []Part, end float64) {
	yours, right := d.Tones(r, q, chosen)[1], q.Tones[1]
	then := wayHome(h, q, yours, at, false) + RingTime
	end = wayHome(h, q, right, then, true) + RingTime
	return []Part{
		{At: at, Name: capital(h.Name(yours)), Yours: true, First: 1},
		{At: then, Name: capital(h.Name(right)), First: 1},
	}, end
}

// Compare sounds the cadence of the key you named, then the right one's.
func (c *circle) Compare(h Host, r Round, q *Question, chosen int,
	at float64) (parts []Part, end float64) {
	yours, yoursMinor := c.key(r, q, chosen)
	right, rightMinor := c.key(r, q, q.Choice)
	cadence(h, yours, yoursMinor, true, at)
	then := at + cadenceLen + RingTime
	cadence(h, right, rightMinor, true, then)
	yoursName, _ := c.Label(h, r, q, chosen)
	rightName, _ := c.Label(h, r, q, q.Choice)
	return []Part{
		{At: at, Name: yoursName, Yours: true, First: 1},
		{At: then, Name: rightName, First: 1},
	}, then + cadenceLen
}

// key is the key a choice stands for: its tonic, and whether it is minor.
func (c *circle) key(r Round, q *Question, choice int) (tonic int,
	minor bool) {
	return c.Tones(r, q, choice)[1].Midi,
		gamut.MinorDegree(r.Choices[choice])
}

// wayHome lets a degree's tone go step by step to the tonic from at, each
// tone named as it sounds, and adds the steps to q.Way, where the staff
// finds them. right tells which colour the names have. It gives when the
// last tone has sounded.
func wayHome(h Host, q *Question, from gamut.Tone, at float64,
	right bool) (end float64) {
	at = max(at, h.Now()+lead)
	way := gamut.WayHome(q.Tones[0], from)
	for i, t := range way {
		when := at + float64(i)*WayGap
		h.Load(t.Midi)
		h.Sound(Strike{At: when, Midi: t.Midi})
		h.SayTone(t, when, right)
		q.Way = append(q.Way, Step{Tone: t, At: when})
	}
	return at + float64(len(way)-1)*WayGap
}
