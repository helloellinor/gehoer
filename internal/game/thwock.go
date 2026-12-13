package game

import (
	"gehoer/internal/sound"
	"math"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Thwock: the sound of a button going down, every button in the app
// (not the piano's keys, which sound their tones). A tactile key of a
// mechanical keyboard: one bright click and a little bottoming out,
// 40 ms, quiet. No low tone, so it stands apart from the knock of a
// wrong answer. Chosen by ear, 2026-12-11 (Sak 119).

var (
	thwockClip *sound.Clip
	thwocked   bool // this frame has had its thwock
)

// makeThwock is the click at 3800 Hz and, 5 ms after, the key
// bottoming out at 2400 Hz, a quarter as loud; 0.3 of full scale.
func makeThwock() *sound.Clip {
	mix := make([]float64, int(clickRate*0.04))
	keyClick(mix, 0, 3800, 8, 1500, 1)
	keyClick(mix, 220, 2400, 5, 1600, 0.25)
	m := 0.0
	for _, v := range mix {
		m = math.Max(m, math.Abs(v))
	}
	for i := range mix {
		mix[i] *= 0.3 / m
	}
	return clipFrom(mix, 1)
}

// keyClick adds to out, from sample at, a burst of noise rung through
// a resonance at fc (sharpness q), dying at decay, at strength g.
func keyClick(out []float64, at int, fc, q, decay, g float64) {
	w := 2 * math.Pi * fc / clickRate
	r := 1 - w/q
	a1, a2 := 2*r*math.Cos(w), -r*r
	y1, y2 := 0.0, 0.0
	for i := at; i < len(out); i++ {
		t := float64(i-at) / clickRate
		x := (rand.Float64()*2 - 1) * math.Exp(-t*decay)
		y := x + a1*y1 + a2*y2
		y2, y1 = y1, y
		out[i] += g * y
	}
}

// keyHeard: some screen took a key pressed this frame (keyHit).
var keyHeard bool

// Basso is the Mac's own «no», for a key no screen takes; the desktop
// build sets it (cmd/gehoer/main_desktop.go).
var Basso = func() {}

// keyHit is rl.IsKeyPressed, noting that the key was taken.
func keyHit(k int32) bool {
	if rl.IsKeyPressed(k) {
		keyHeard = true
		return true
	}
	return false
}

// keyThwock, at the end of a frame, sounds a key of the keyboard gone
// down, any key from the space bar to the number pad's (letters,
// digits, space, return, esc, the arrows): a thwock if a screen took
// it or a field is typed in, Basso if nothing did. The modifiers
// (shift, ctrl, cmd) lie above the range and stay silent.
func keyThwock() {
	heard := keyHeard || Typing()
	keyHeard = false
	if touch {
		return
	}
	for k := int32(rl.KeySpace); k <= rl.KeyKpEqual; k++ {
		if rl.IsKeyPressed(k) {
			if heard {
				thwock()
			} else {
				Basso()
			}
			return
		}
	}
}

// thwock plays the sound of a button going down, once a frame however
// many times the press is asked about.
func thwock() {
	if thwocked || thwockClip == nil {
		return
	}
	thwocked = true
	thwockClip.Play()
}
