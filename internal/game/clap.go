package game

import (
	"math"

	"gehoer/internal/sound"
)

// Klapp: the sound of a stroke in Rytme, after the hand clap of the
// TR-808 drum machine (asked for, 2026-12-11). That clap is noise
// through a band round 1 kHz, let through in three quick bursts a
// hundredth of a second apart, as several hands that do not quite
// meet, and then a longer tail, the room.

var clapClip *sound.Clip

// clap gives the clap, made the first time it is asked for.
func clap() *sound.Clip {
	if clapClip == nil {
		clapClip = makeClap()
	}
	return clapClip
}

// makeClap is three bursts at 0, 10 and 20 ms, each dying in a few
// ms, and from 30 ms the tail, dying over a tenth of a second; a
// little of a brighter band on top for the snap. 0.25 s in all.
func makeClap() *sound.Clip {
	return makeClapAt(1)
}

var claveClip *sound.Clip

// clave is the left hand's sound: the 808's claves, a short wooden
// tone, so the two hands are heard apart (Sak 173; the clap an octave
// darker was too like the right hand's).
func clave() *sound.Clip {
	if claveClip == nil {
		claveClip = makeClave()
	}
	return claveClip
}

// makeClave is the 808's claves: a sine near 2.5 kHz with a touch of
// its fifth below, struck hard and dying over some 25 ms. 0.12 s.
func makeClave() *sound.Clip {
	mix := make([]float64, int(clickRate*0.12))
	for i := range mix {
		t := float64(i) / clickRate
		decay := math.Exp(-t / 0.025)
		mix[i] = decay * (math.Sin(2*math.Pi*2500*t) +
			0.35*math.Sin(2*math.Pi*1670*t))
	}
	peak := 0.0
	for _, v := range mix {
		peak = max(peak, v, -v)
	}
	return clipFrom(mix, 0.6/peak) // as loud as the clap
}

// makeClapAt makes the clap with its bands at pitch times their own.
func makeClapAt(pitch float64) *sound.Clip {
	mix := make([]float64, int(clickRate*0.25))
	ms := func(t float64) int { return int(clickRate * t / 1000) }
	for i := 0; i < 3; i++ {
		keyClick(mix, ms(float64(i)*10), 1100*pitch, 4, 420, 1)
	}
	keyClick(mix, ms(30), 1100*pitch, 4, 30, 0.9)
	keyClick(mix, ms(30), 2400*pitch, 5, 55, 0.25)
	// 0.6 of full scale: over the beat's click, under the piano
	peak := 0.0
	for _, v := range mix {
		peak = max(peak, v, -v)
	}
	return clipFrom(mix, 0.6/peak)
}
