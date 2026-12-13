package sound

import "math"

// Onset is when a sound strikes, in seconds from its start: the first
// moment its low end (under some 800 Hz) reaches half its peak loudness.
// For a piano tone that is the hammer on the string; for a spoken word it
// is the stressed vowel, the beat the ear hears the word on, not the hiss
// of an «s» or the click of a «t» before it, which lie high. Played
// together, two sounds are heard as one when their onsets fall together,
// not their starts.
func Onset(samples []float32, channels int, rate float64) float64 {
	if channels < 1 || rate <= 0 || len(samples) < channels {
		return 0
	}
	frames := len(samples) / channels
	// a low pass in two steps, then the loudness over 20 ms, every 10 ms
	k := 1 - math.Exp(-2*math.Pi*800/rate)
	low := make([]float64, frames)
	var y1, y2 float64
	for i := 0; i < frames; i++ {
		y1 += k * (float64(samples[i*channels]) - y1)
		y2 += k * (y1 - y2)
		low[i] = y2
	}
	win, step := max(1, int(rate*0.02)), max(1, int(rate*0.01))
	var env []float64
	peak := 0.0
	for start := 0; start+win <= frames; start += step {
		sum := 0.0
		for _, v := range low[start : start+win] {
			sum += v * v
		}
		m := math.Sqrt(sum / float64(win))
		env = append(env, m)
		peak = math.Max(peak, m)
	}
	for i, m := range env {
		if m >= peak/2 {
			return float64(i*step) / rate
		}
	}
	return 0
}
