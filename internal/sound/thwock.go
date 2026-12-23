package sound

import "math"

// Thwock: the sound of a button going down, every button in the app
// (not the piano's keys, which sound their tones). A tactile key of a
// mechanical keyboard: one bright click and a little bottoming out,
// 40 ms, quiet. No low tone, so it stands apart from the knock of a
// wrong answer. Chosen by ear, 2026-12-11 (Sak 119). When it is played
// is the game's (internal/game/thwock.go).

// MakeThwock is the click at 3800 Hz and, 5 ms after, the key
// bottoming out at 2400 Hz, a quarter as loud; 0.3 of full scale.
func MakeThwock() *Clip {
	mix := make([]float64, int(sampleRate*0.04))
	keyClick(mix, 0, 3800, 8, 1500, 1)
	keyClick(mix, 220, 2400, 5, 1600, 0.25)
	return clipFrom(toPeak(mix, 0.3), 1)
}

// keyClick adds to out, from sample at, a burst of noise rung through
// a resonance at fc (sharpness q), dying at decay, at strength g.
func keyClick(out []float64, at int, fc, q, decay, g float64) {
	w := 2 * math.Pi * fc / sampleRate
	r := 1 - w/q
	a1, a2 := 2*r*math.Cos(w), -r*r
	y1, y2 := 0.0, 0.0
	for i := at; i < len(out); i++ {
		t := float64(i-at) / sampleRate
		x := (random()*2 - 1) * math.Exp(-t*decay)
		y := x + a1*y1 + a2*y2
		y2, y1 = y1, y
		out[i] += g * y
	}
}
