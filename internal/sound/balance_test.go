package sound

import (
	"math"
	"testing"
)

// The balance of Rytme's sounds, reckoned from their samples as a small
// phone speaker would give them. Nothing is played.

// small is s through a phone's speaker: next to nothing under some 700 Hz.
func small(s []float64) []float64 {
	out := append([]float64(nil), s...)
	k := math.Exp(-2 * math.Pi * 700 / sampleRate)
	for range 2 {
		x1, y := 0.0, 0.0
		for i, x := range out {
			y = k * (y + x - x1)
			x1 = x
			out[i] = y
		}
	}
	return out
}

// band is what of s lies about f, some half an octave.
func band(s []float64, f float64) []float64 {
	w := 2 * math.Pi * f / sampleRate
	alpha := math.Sin(w) / (2 * 3)
	a0, a1, a2 := 1+alpha, -2*math.Cos(w), 1-alpha
	out := make([]float64, len(s))
	var x1, x2, y1, y2 float64
	for i, x := range s {
		y := (alpha*x - alpha*x2 - a1*y1 - a2*y2) / a0
		x2, x1, y2, y1 = x1, x, y1, y
		out[i] = y
	}
	return out
}

// level is the loudest 20 ms of s, in dB under full scale: about as long
// as the ear gathers so short a sound.
func level(s []float64) float64 {
	n, sum, most := int(sampleRate*0.02), 0.0, 0.0
	for i, v := range s {
		sum += v * v
		if i >= n {
			sum -= s[i-n] * s[i-n]
		}
		most = max(most, sum/float64(n))
	}
	return 10 * math.Log10(most)
}

func floats(t *testing.T, make func() *Clip) []float64 {
	var out []float64
	for _, v := range samplesOf(clip(t, make)) {
		out = append(out, float64(v)/32768)
	}
	return out
}

// At the click's own pitch it is far over a drum struck with it, and so is
// heard through it: 10 dB is twice as loud. The first beat stands out from
// the others.
func TestClickIsHeardOverTheDrums(t *testing.T) {
	beat, one := floats(t, MakeBeat), floats(t, MakeDownbeat)
	for _, d := range []struct {
		name string
		drum []float64
	}{
		{"clap", floats(t, makeClap)}, {"clave", floats(t, makeClave)},
	} {
		for _, c := range []struct {
			name  string
			click []float64
			pitch float64
		}{{"beat", beat, 3400}, {"first beat", one, 5100}} {
			over := level(band(small(c.click), c.pitch)) -
				level(band(small(d.drum), c.pitch))
			whole := level(small(c.click)) - level(small(d.drum))
			t.Logf("%s: %+.1f dB over the %s at its pitch, "+
				"%+.1f in all", c.name, over, d.name, whole)
			if over < 10 {
				t.Errorf("%s: %.1f dB over the %s, want 10",
					c.name, over, d.name)
			}
		}
	}
	if up := level(small(one)) - level(small(beat)); up < 3 {
		t.Errorf("the first beat is %.1f dB over the others", up)
	}
}

// All of Rytme's sounds that can fall together, at once, are not clipped,
// also when strokes come close; answers sound at half their strength.
func TestNothingIsClipped(t *testing.T) {
	mix := make([]float64, sampleRate)
	add := func(s []float64, at, gain float64) {
		for i, v := range s {
			mix[int(at*sampleRate)+i] += gain * math.Abs(v)
		}
	}
	clap, clave := floats(t, makeClap), floats(t, makeClave)
	add(floats(t, MakeDownbeat), 0.25, 1)
	for i := range 3 { // sixteenths, as fast as the tempo goes
		add(clap, 0.125*float64(i), 1)
		add(clave, 0.125*float64(i), 1)
	}
	if peak := peakOf(mix); peak > 1 {
		t.Errorf("the strokes and the click reach %.2f", peak)
	}
	pop := peakOf(floats(t, MakePop)) * AnswerGain
	if peak := pop + peakDownbeat; peak > 1.02 {
		t.Errorf("the answer and the click reach %.2f", peak)
	}
}
