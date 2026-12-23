// Package control is what the player presses: buttons, the rows of a
// scrolling list, and the fingers, mouse and keys that press them. Each
// frame begins with BeginFrame; then a screen asks Pressed, Held or
// Clicked of each of its buttons.
package control

import (
	"math"
	"strings"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Click sounds a button going down. The game gives it its sound when it
// makes its sounds (game.New); until then a button is silent.
var Click = func() {}

// OnPiano is true while the finger is on a key of the piano, which lies
// over the edges of the buttons: there the key gets the tap, not the
// button.
var OnPiano bool

// OnPianoAt reports whether a point is on a key of the piano and not on
// a control button. The exercise sets it every frame it is shown, and
// BeginFrame takes it away again, so nil means no piano on the screen. It
// is a variable because the piano belongs to the exercise, which lies
// above this package and is unknown to it.
var OnPianoAt func(rl.Vector2) bool

// TapsFrom is when taps are taken again: those before it are dropped,
// so a tap meant for the last question neither presses nor lights a
// board's button.
var TapsFrom float64

var (
	// fingers tells whether the platform hands over the fingers itself
	// (BeginFrame's taps); if not, the pointer is read from raylib.
	fingers bool
	// frameTaps are this frame's taps on the canvas.
	frameTaps []rl.Vector2
	// lastTap is where the last finger came down that the game took,
	// and lastTapAt when: a button shows pressed by the same taps that
	// press it.
	lastTap   rl.Vector2
	lastTapAt float64
	// releasedAt is when the finger last left a touch screen whose
	// fingers raylib reads. With fingers, lastTapAt is used instead.
	releasedAt float64
	// clickFrom is where the mouse button last went down (Clicked).
	clickFrom rl.Vector2
	// keyDownAt is when each key was last seen down (KeyHeld).
	keyDownAt = map[int32]float64{}
)

// How long a button stays lit after what pressed it is gone, in seconds,
// so that even the shortest tap is seen.
const (
	litAfterTap = 0.15
	litAfterKey = 0.12
)

// BeginFrame takes in this frame's fingers and clicks. The piano is
// forgotten until the exercise says where it lies again.
//
// taps gives every finger that came down since the last frame, in window
// pixels, so no tap is lost however quick (game.Platform's Taps). Nil is
// a platform that gives none: the mouse is read from raylib.
func BeginFrame(taps func() []rl.Vector2) {
	readTaps(taps)
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		clickFrom = look.MousePos()
	}
	OnPianoAt = nil
}

func readTaps(taps func() []rl.Vector2) {
	frameTaps = frameTaps[:0]
	fingers = taps != nil
	if !fingers {
		return
	}
	now := look.Seconds()
	came := taps() // asked for even when dropped, so they are used up
	if now < TapsFrom {
		return
	}
	for _, p := range came {
		frameTaps = append(frameTaps, onCanvas(p))
	}
	if len(frameTaps) > 0 {
		lastTap, lastTapAt = frameTaps[len(frameTaps)-1], now
	}
}

// onCanvas is where on the canvas a finger at p, in window pixels, lies.
func onCanvas(p rl.Vector2) rl.Vector2 {
	scale, o := look.ViewScale()
	return rl.NewVector2((p.X-o.X)/scale, (p.Y-o.Y)/scale)
}

// touchCount is how many fingers are on the glass now, and touchAt where
// finger i of them is, in window pixels. They are raylib's; a test puts
// fingers of its own there.
var (
	touchCount = rl.GetTouchPointCount
	touchAt    = rl.GetTouchPosition
)

// HeldOf reports whether button i of pads is held down by a finger or
// the mouse. The rhythm page asks: it has a pad for each hand, and a
// half note must be let go in time.
//
// Each finger holds the pad it is nearest, also when it has slid a
// little off it. The mouse button would not do for fingers: raylib has
// it down until the last of them is lifted.
func HeldOf(pads []Button, i int) bool {
	n := touchCount()
	for f := range n {
		if nearest(pads, onCanvas(touchAt(f))) == i {
			return true
		}
	}
	return n == 0 && rl.IsMouseButtonDown(rl.MouseButtonLeft)
}

// nearest is which of bs lies nearest p; the first of two as near.
func nearest(bs []Button, p rl.Vector2) int {
	best, least := 0, float32(math.MaxFloat32)
	for i, b := range bs {
		r := b.Rect
		// how far outside it p is, to the side and up or down
		dx := max(r.X-p.X, 0, p.X-(r.X+r.Width))
		dy := max(r.Y-p.Y, 0, p.Y-(r.Y+r.Height))
		if d := dx*dx + dy*dy; d < least {
			best, least = i, d
		}
	}
	return best
}

// Hovered reports whether b is lit: the mouse is over it, or its key is
// held. A finger does not hover, so on a phone b is lit while the finger
// on it is down and a moment after, and then comes up again.
func Hovered(b Button) bool {
	if fingers {
		return litByTap(b) || KeyHeld(b.Key)
	}
	if look.Touch && !touching() {
		return false
	}
	return KeyHeld(b.Key) ||
		rl.CheckCollisionPointRec(look.MousePos(), b.Rect)
}

// litByTap reports whether the last tap the game took came down on b,
// and its finger is still down or was a moment ago.
func litByTap(b Button) bool {
	on := lastTapAt > 0 && rl.CheckCollisionPointRec(lastTap, b.Rect)
	return on && (rl.IsMouseButtonDown(rl.MouseButtonLeft) ||
		look.Seconds()-lastTapAt < litAfterTap)
}

// touching reports whether a finger is on the screen, or was a moment
// ago, where raylib reads the fingers: it gives them as a mouse.
func touching() bool {
	if rl.IsMouseButtonReleased(rl.MouseButtonLeft) {
		releasedAt = look.Seconds()
	}
	return rl.IsMouseButtonDown(rl.MouseButtonLeft) ||
		look.Seconds()-releasedAt <= litAfterTap
}

// Held tells whether the thing under the pointer is pressed down. On a
// phone the finger on it presses it. On the Mac the pointer over it
// only lights it; it goes down while the mouse button, or its key, is
// held (Sak 164). Everything that can be pressed asks here: buttons,
// cards, rows, the gear (Sak 177).
func Held(b Button) bool {
	if !Hovered(b) {
		return false
	}
	return look.Touch || fingers || KeyHeld(b.Key) ||
		rl.IsMouseButtonDown(rl.MouseButtonLeft)
}

// KeyHeld reports whether the key a button shows is held down, or was
// let go only a moment ago: the button on the screen goes down with the
// key on the keyboard, as if clicked.
func KeyHeld(name string) bool {
	if look.Touch || name == "" {
		return false
	}
	var keys []int32
	switch name {
	case "mellomrom":
		keys = []int32{rl.KeySpace}
	case "return":
		keys = []int32{rl.KeyEnter, rl.KeyKpEnter}
	case "esc":
		keys = []int32{rl.KeyEscape}
	default:
		r := []rune(strings.ToUpper(name))
		if len(r) != 1 || !letterOrDigit(r[0]) {
			return false // two keys together («V 2»): not shown
		}
		keys = []int32{int32(r[0])}
	}
	now := look.Seconds()
	for _, k := range keys {
		if rl.IsKeyDown(k) {
			keyDownAt[k] = now
			return true
		}
		if now-keyDownAt[k] < litAfterKey {
			return true
		}
	}
	return false
}

func letterOrDigit(r rune) bool {
	return r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}

// Pressed reports whether b is pressed this frame; it sounds as it goes
// down.
func Pressed(b Button) bool {
	if PressedSilently(b) {
		Click() // every button sounds as it goes down
		return true
	}
	return false
}

// PressedSilently is Pressed without the click, for what makes a sound
// of its own: the pads of the rhythm page clap.
func PressedSilently(b Button) bool {
	if fingers {
		for _, p := range frameTaps {
			if rl.CheckCollisionPointRec(p, b.Rect) &&
				(OnPianoAt == nil || !OnPianoAt(p)) {
				return true
			}
		}
		return false
	}
	if OnPiano {
		return false
	}
	return rl.IsMouseButtonPressed(rl.MouseButtonLeft) && !CtrlDown() &&
		rl.CheckCollisionPointRec(look.MousePos(), b.Rect)
}

// Clicked is a press that leads to another screen: a card, a row, the
// way back. On the Mac it is taken when the mouse button is let go
// over the thing it went down on, so the thing is seen pressed first
// (Sak 177). With a finger it is a press as any other.
func Clicked(b Button) bool {
	if look.Touch || fingers {
		return Pressed(b)
	}
	Pressed(b) // for its click: it sounds as it goes down
	left := rl.MouseButtonLeft
	if OnPiano || CtrlDown() || !rl.IsMouseButtonReleased(left) {
		return false
	}
	return rl.CheckCollisionPointRec(clickFrom, b.Rect) &&
		rl.CheckCollisionPointRec(look.MousePos(), b.Rect)
}

// RightClick is a click with the right button, or, as on a Mac, with
// the left one while Ctrl is held.
func RightClick() bool {
	return rl.IsMouseButtonPressed(rl.MouseButtonRight) ||
		rl.IsMouseButtonPressed(rl.MouseButtonLeft) && CtrlDown()
}

// CtrlDown is either Ctrl key held.
func CtrlDown() bool {
	return rl.IsKeyDown(rl.KeyLeftControl) ||
		rl.IsKeyDown(rl.KeyRightControl)
}
