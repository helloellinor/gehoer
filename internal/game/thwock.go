package game

import (
	"gehoer/internal/control"
	"gehoer/internal/look"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// When a button's thwock is played; the sound itself is made in
// internal/sound (thwock.go).

var (
	thwockClip *sound.Clip
	thwocked   bool // this frame has had its thwock
)

// every button pressed sounds the thwock
func init() { control.Click = thwock }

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
	if look.Touch {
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
