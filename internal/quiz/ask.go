package quiz

import (
	"slices"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
)

// Strike is a tone to sound: when, on the clock of Host.Now, and which.
type Strike struct {
	At   float64
	Midi int
	// Show: its key goes down also before the answer, for it gives
	// nothing away (a cadence).
	Show bool
	// Low: of a cadence, below the key's own octave. Its key is lit dark.
	Low bool
}

// lead is a short wait before the first tone, so it is not cut while the
// sound stream wakes up.
const lead = 0.15

// The times of a cadence: four chords, then a breath, then the tone.
const (
	// ChordGap is from one chord of a cadence to the next.
	ChordGap = 0.75
	// cadenceLen is from the first chord to the tone asked.
	cadenceLen = 3*ChordGap + 1.15
	// circleGap is the breath between the two cadences of the circle.
	circleGap = 0.6
	// circleLen is from the first chord to the last of the two cadences.
	circleLen = cadenceLen + circleGap + 3*ChordGap
)

// Ask sounds the shape's tones, together or one by one.
func (s *shape) Ask(h Host, r Round, q *Question, at float64) {
	s.play(h, r, q.Tones, at)
}

// play sounds these tones as the shape's own.
func (s *shape) play(h Host, r Round, tones []gamut.Tone, at float64) {
	// ready every tone first, and count the time from when they are ready
	for _, t := range tones {
		h.Load(t.Midi)
	}
	at = max(at, h.Now()+lead)
	for i, t := range r.InOrder(tones) {
		when := at
		if r.Style != drill.StyleTogether {
			when += float64(i) * shapes[s.kind].ToneGap
		}
		h.Sound(Strike{At: when, Midi: t.Midi})
	}
}

// Length is that of the tones one by one; together they take no time.
func (s *shape) Length(r Round, tones int) float64 {
	if r.Style == drill.StyleTogether {
		return 0
	}
	return float64(tones-1) * shapes[s.kind].ToneGap
}

// Ask sounds a cadence that sets the key, and then the degree alone.
func (*degree) Ask(h Host, _ Round, q *Question, at float64) {
	at = max(at, h.Now()+lead)
	cadence(h, q.Tones[0].Midi, false, true, at)
	m := q.Tones[1].Midi
	h.Load(m)
	h.Sound(Strike{At: at + cadenceLen, Midi: m})
}

// Length is that of the cadence, up to the tone after it.
func (*degree) Length(Round, int) float64 { return cadenceLen }

// Ask sounds the home key's cadence and then the new key's. A signature
// is read, and silent till it is answered.
func (c *circle) Ask(h Host, r Round, q *Question, at float64) {
	if c.signatureRead && !r.Answered {
		return
	}
	at = max(at, h.Now()+lead)
	cadence(h, q.Tones[0].Midi, false, true, at)
	// the new key's chords are not lit on the keys before the answer:
	// there the eye could read what the ear is asked
	tonic, minor := c.key(r, q, q.Choice)
	cadence(h, tonic, minor, r.Answered, at+cadenceLen+circleGap)
}

// Length is that of the two cadences, or none for a signature not yet
// answered.
func (c *circle) Length(r Round, _ int) float64 {
	if c.signatureRead && !r.Answered {
		return 0
	}
	return circleLen
}

// cadence sounds a cadence on the tonic t from at: I–IV–V–I, and in minor
// i–iv–V–i. show tells whether its keys go down before the answer.
func cadence(h Host, t int, minor, show bool, at float64) {
	third, sixth := 4, 9
	if minor {
		third, sixth = 3, 8
	}
	// close chords round the tonic, the root of each an octave below, as
	// they sound: lying down the key's octave is the right one and the
	// bass lies in the left (pianoRange in game); upright, with one
	// octave, the bass sounds as deep as ever and is lit on the key of its
	// name. Below the key's octave a tone is lit dark; a tone off the keys
	// above it sounds in the octave on them
	high := h.HighKey()
	chords := [...][4]int{
		{t - 12, t, t + third, t + 7}, // I
		{t - 7, t, t + 5, t + sixth},  // IV
		{t - 5, t - 1, t + 2, t + 7},  // V, major in minor too
		{t - 12, t, t + third, t + 7}, // I
	}
	for i, chord := range chords {
		var struck []int
		for _, m := range chord {
			for m > high {
				m -= 12
			}
			if slices.Contains(struck, m) {
				continue
			}
			struck = append(struck, m)
			h.Load(m)
			h.Sound(Strike{At: at + float64(i)*ChordGap, Midi: m,
				Show: show, Low: m < t})
		}
	}
}

// InOrder are tones in the order they are played and written.
func (r Round) InOrder(tones []gamut.Tone) []gamut.Tone {
	if r.Style != drill.StyleDown {
		return tones
	}
	turned := slices.Clone(tones)
	slices.Reverse(turned)
	return turned
}
