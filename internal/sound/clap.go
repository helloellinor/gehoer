package sound

import "math"

// Klapp: the sound of a stroke in Rytme, after the hand clap of the
// TR-808 drum machine (asked for, 2026-12-11). That clap is noise
// through a band round 1 kHz, let through in three quick bursts a
// hundredth of a second apart, as several hands that do not quite
// meet, and then a longer tail, the room.

var clapClip *Clip

// Clap gives the clap, made the first time it is asked for.
func Clap() *Clip {
	if clapClip == nil {
		clapClip = makeClap()
	}
	return clapClip
}

// makeClap is the body, dying over a tenth of a second, with a little of a
// brighter band for the snap, and two fainter bursts at 8 and 16 ms. The
// 808 has its bursts before the body, which so comes 30 ms after the clap
// begins: beside a click it was heard late. Here the first is the hardest,
// and the clap falls where it is put. 0.25 s in all.
func makeClap() *Clip {
	mix := make([]float64, int(sampleRate*0.25))
	ms := func(t float64) int { return int(sampleRate * t / 1000) }
	keyClick(mix, 0, 1100, 4, 420, 1.2)
	keyClick(mix, 0, 2400, 5, 55, 0.3)
	keyClick(mix, 0, 1100, 4, 34, 1)
	keyClick(mix, ms(8), 1100, 4, 420, 0.7)
	keyClick(mix, ms(16), 1100, 4, 420, 0.45)
	return clipFrom(toPeak(mix, peakClap), 1)
}

var claveClip *Clip

// Clave is the left hand's sound: the 808's claves, a short wooden
// tone, so the two hands are heard apart (Sak 173; the clap an octave
// darker was too like the right hand's).
func Clave() *Clip {
	if claveClip == nil {
		claveClip = makeClave()
	}
	return claveClip
}

// makeClave is the 808's claves: a sine near 2.5 kHz with a touch of
// its fifth below, struck hard and dying over some 25 ms. 0.12 s.
func makeClave() *Clip {
	mix := make([]float64, int(sampleRate*0.12))
	for i := range mix {
		t := float64(i) / sampleRate
		decay := math.Exp(-t / 0.025)
		mix[i] = decay * (math.Sin(2*math.Pi*2500*t) +
			0.35*math.Sin(2*math.Pi*1670*t))
	}
	return clipFrom(toPeak(mix, peakClave), 1)
}
