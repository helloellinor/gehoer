package game

import (
	"gehoer/internal/look"
	"gehoer/internal/piano"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// piano3D is the piano on the exercise screen, and the hands on it: the
// player's finger, and the ghost that plays what sounds. It knows nothing
// of the question; where it stands and which tones it has are given it.
type piano3D struct {
	// surface is the piano as it is shown: its picture, and how far
	// down each key is
	surface piano.Surface
	// lights are the keys that go down in gold as the tones sound
	lights piano.Lights
	// names are the pictures of the names on the keys
	names piano.Names
	held  int // the key the finger holds down, -1 for none
	slid  int // the key a sliding finger last sounded, else held
	// keys sounded as the finger came down (tapped), till a frame
	// takes the tap
	sounded [24]bool
	// others are the keys struck by the fingers beside the one that is
	// followed, while there are any (cameOnto)
	others [24]bool
}

// keyAt is the key under a point of the canvas, on the piano drawn in r;
// -1 when there is none.
func (p *piano3D) keyAt(pt rl.Vector2, r rl.Rectangle) int {
	w, h := p.surface.Size()
	return piano.KeyAt(pt, r, w, h)
}

// strike starts the press animation of a key, and reports whether it is
// still to sound: not when it did so as the finger came down.
func (p *piano3D) strike(k int) (sounds bool) {
	p.surface.Strike(k)
	return !p.sounded[k]
}

// tapped notes that key k sounds ahead of the frame, which then strikes
// it silently.
func (p *piano3D) tapped(k int) { p.sounded[k] = true }

// slidOnto notes that a finger has slid onto key k, -1 for none, and
// reports whether the key is to sound now, ahead of the frame: not one
// the finger was on already.
func (p *piano3D) slidOnto(k int) (sounds bool) {
	if k < 0 || k == p.slid {
		return false
	}
	p.slid = k
	if k == p.held || p.sounded[k] {
		return false
	}
	p.tapped(k)
	return true
}

// cameOnto reports whether the finger the frame follows has come onto key k,
// -1 for none, without a tap, so that the key is still to be struck. tapped
// are the keys the frame's taps have struck, aside whether one came down
// beside them, on a button, and fingers how many are on the screen.
//
// When the first of several fingers lifts, Android puts the next in its
// place: that one has not slid, and its key was struck as it came down. A
// new finger gets the lowest free number, and so may come in ahead of one
// that is down already, which is followed again when the new one lifts.
func (p *piano3D) cameOnto(k int, tapped *[24]bool, aside bool,
	fingers int) bool {
	came := k >= 0 && k != p.held && !tapped[k] && !p.others[k]
	for i, t := range tapped {
		p.others[i] = p.others[i] || t
	}
	// the followed finger is a new one, on a key or beside them
	ahead := k >= 0 && tapped[k] || k < 0 && aside
	if ahead && k != p.held && p.held >= 0 {
		p.others[p.held] = true // still down, behind the new one
	}
	if k >= 0 {
		p.others[k] = false // the followed finger's own now
	}
	if fingers < 2 {
		p.others = [24]bool{}
	}
	return came
}

// hold ends the frame's reading of the finger: it is on key k now, -1 for
// none. A finger that slides sounds only a key after this one.
func (p *piano3D) hold(k int) {
	p.held, p.slid = k, k
	p.sounded = [24]bool{}
}

// light strikes the key of the tone ev and holds it down in gold until
// down: on a piano with these keys, an octave up or down to bring it onto
// them, in a lighter gold for a tone above them and a darker for one below.
func (p *piano3D) light(ev run.Event, keys piano.Range, down float64) {
	shade := keys.Shade(ev.Midi)
	if ev.Low {
		// the cadence's bass, below the key's octave
		shade = piano.Below
	}
	p.lights.Strike(piano.Stroke{Key: keys.Key(ev.Midi),
		Shade: shade, Until: down, Open: ev.Show}, look.Seconds())
}
