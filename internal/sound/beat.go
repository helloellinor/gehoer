package sound

import "math"

// The metronome of Rytme. The beat was a button's thwock at first, 2 ms of
// it in all, and was lost under the drums (2026-12-27). Now it rings for a
// hundredth of a second or so, high up, where a phone's speaker is strong
// and the drums are not. The first of a bar is a fifth higher, longer and
// louder: the one is known by the ear alone.

// AnswerGain is how strong the sound of an answer is in Rytme, where a click
// may come with it.
const AnswerGain = 0.48

// How loud each sound of Rytme is, of full scale. A click, a drum in each
// hand and an answer's sound may all fall together, and must not go over 1.
const (
	peakDownbeat = 0.52
	peakBeat     = 0.40
	peakClap     = 0.30
	peakClave    = 0.15
)

// MakeBeat is the click on a beat.
func MakeBeat() *Clip { return clipFrom(beatMix(3400, 0.008, peakBeat), 1) }

// MakeDownbeat is the click on the first beat of a bar.
func MakeDownbeat() *Clip {
	return clipFrom(beatMix(5100, 0.013, peakDownbeat), 1)
}

// beatMix is a struck piece of hard wood: a tone at f that dies to about a
// third in every ring seconds, an octave under it for body, and the knock
// itself.
func beatMix(f, ring, peak float64) []float64 {
	mix := make([]float64, int(sampleRate*ring*7))
	keyClick(mix, 0, f, 5, 1500, 0.15)
	for i := range mix {
		t := float64(i) / sampleRate
		w := 2 * math.Pi * f * t
		mix[i] += math.Exp(-t/ring) *
			(math.Sin(w) + 0.35*math.Sin(w/2))
	}
	return toPeak(mix, peak)
}
