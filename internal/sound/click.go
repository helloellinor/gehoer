package sound

// The sounds the game makes in code, not recorded: the knock of a
// wrong answer, the pop of a right one, the twinkle of a star (here),
// the clap and the claves of Rytme (clap.go), the thwock of a button
// (thwock.go).

import (
	"encoding/binary"
	"math"
	"math/rand"
)

// random gives the noise in the sounds, a number from 0 up to 1: new every
// time, so no two are quite alike. The tests put a fixed row of numbers in
// its place, to know the sounds sample by sample.
var random = rand.Float64

// clickDry is the click of a wrong answer as it was first made, kept as it
// is (archived also as assets/arkiv/klikk-turr.wav): short and dry, a knock
// with a little noise on it, 60 ms.
func clickDry() []float64 {
	const length = 0.06
	n := int(sampleRate * length)
	out := make([]float64, n)
	for i := range out {
		t := float64(i) / sampleRate
		knock := math.Sin(2*math.Pi*170*t) * math.Exp(-t*70)
		noise := (random()*2 - 1) * math.Exp(-t*260)
		out[i] = 0.55*knock + 0.35*noise
	}
	return out
}

// MakeClick is the click of a wrong answer: the dry knock as it was first
// made, with a low thump under it for body. (A wet room round it was tried,
// 2026-12-07, and taken off again: it was better dry.)
func MakeClick() *Clip {
	mix := clickBody() // the longer of the two
	for i, v := range clickDry() {
		mix[i] += v
	}
	return clipFrom(mix, 0.8) // as the dry one was
}

// clickBody is the low thump under the knock, its «thwep»: a sine that
// falls from 110 Hz to about 55 as it fades, in some 0.15 seconds.
func clickBody() []float64 {
	const length = 0.16
	n := int(sampleRate * length)
	out := make([]float64, n)
	phase := 0.0
	for i := range out {
		t := float64(i) / sampleRate
		f := 55 + 55*math.Exp(-t*30) // the pitch falls
		phase += 2 * math.Pi * f / sampleRate
		attack := math.Min(1, t/0.002) // no click of its own at the start
		out[i] = 0.5 * math.Sin(phase) * attack * math.Exp(-t*22)
	}
	return out
}

// MakePop is the sound of a right answer: the knock's opposite, without a
// tone of its own, so it says nothing of pitch. A pop that sweeps quickly
// upwards, a drop into water, and over it a bright rustle that fades:
// some 0.14 seconds. It is the loudest sound made here, louder than the
// knock: the voice and the tones come with it, and it must be heard over
// them.
func MakePop() *Clip {
	// far too high a gain, on purpose: clipFrom stops it at full scale
	return clipFrom(popSamples(), 10)
}

func popSamples() []float64 {
	const length = 0.14
	n := int(sampleRate * length)
	out := make([]float64, n)
	phase := 0.0
	var hp, lp float64 // the rustle: white noise, high-passed and softened
	prev := 0.0
	for i := range out {
		t := float64(i) / sampleRate
		// the pop: from 350 Hz up towards 1450, at 1165 after 30 ms,
		// too fast to be a note
		f := 350 + 1100*(1-math.Exp(-t*45))
		phase += 2 * math.Pi * f / sampleRate
		attack := math.Min(1, t/0.0015)
		pop := math.Sin(phase) * attack * math.Exp(-t*32)
		// the rustle: noise from about 1.1 kHz up, softened at the
		// top, starting a breath after the pop
		w := random()*2 - 1
		hp = 0.86 * (hp + w - prev)
		prev = w
		lp += 0.6 * (hp - lp)
		rise := math.Min(1, math.Max(0, (t-0.008)/0.01))
		rustle := lp * rise * math.Exp(-t*30)
		out[i] = 0.7*pop + 0.35*rustle
	}
	return out
}

// loudest is the size of the loudest sample in mix.
func loudest(mix []float64) float64 {
	peak := 0.0
	for _, v := range mix {
		peak = max(peak, v, -v)
	}
	return peak
}

// toPeak turns mix up or down until its loudest sample is peak, and gives
// it back.
func toPeak(mix []float64, peak float64) []float64 {
	gain := peak / loudest(mix)
	for i := range mix {
		mix[i] *= gain
	}
	return mix
}

// clipFrom makes a clip of samples at a gain, kept under full scale.
func clipFrom(mix []float64, gain float64) *Clip {
	if peak := loudest(mix); peak*gain > 0.98 {
		gain = 0.98 / peak
	}
	data := make([]byte, 2*len(mix))
	for i, v := range mix {
		binary.LittleEndian.PutUint16(data[2*i:], uint16(int16(v*32767*gain)))
	}
	return ClipOf(data)
}

// MakeTwinkle is the sound of a won star: glass, struck lightly four times
// in quick succession, each time a little higher and fainter. Each strike
// is three partials that are no harmonics of one another, high up, as a
// small glass or a wind chime rings: bright, but not a note to be named.
func MakeTwinkle() *Clip {
	return clipFrom(twinkleSamples(), 0.5)
}

func twinkleSamples() []float64 {
	const length = 0.5
	out := make([]float64, int(sampleRate*length))
	// the partials of a struck glass, as ratios to its lowest
	ratios := [...]float64{1, 2.32, 4.25}
	strikes := [...]struct{ at, f, gain float64 }{
		{0, 2350, 1}, {0.055, 2900, 0.8}, {0.1, 3350, 0.65}, {0.16, 3900, 0.5},
	}
	for _, st := range strikes {
		start := int(st.at * sampleRate)
		for i := start; i < len(out); i++ {
			t := float64(i-start) / sampleRate
			attack := math.Min(1, t/0.001)
			v := 0.0
			for k, r := range ratios {
				// the higher partials die sooner
				v += math.Sin(2*math.Pi*st.f*r*t) *
					math.Exp(-t*(14+18*float64(k))) /
					float64(k+1)
			}
			out[i] += 0.5 * st.gain * attack * v
		}
	}
	return out
}
