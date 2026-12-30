// Package control is what the player presses: buttons, the rows of a
// scrolling list, and the fingers, mouse and keys that press them. Each
// frame begins with BeginFrame; then a screen asks Pressed, Held or
// Clicked of each of its buttons.
package control

import (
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

// Tap is a finger that came down: where, and when by look.Seconds. The
// frame that hears of it comes later, by up to its own length. When is 0
// where the platform does not tell.
type Tap struct {
	At   rl.Vector2
	When float64
}

// DownAt gives when a key last went down, or the mouse button (Mouse), by
// look.Seconds; 0 when it is not known. The game sets it from its platform;
// nil knows none.
var DownAt func(key int32) float64

// Mouse is the left mouse button to DownAt: no key has the number 0.
const Mouse int32 = 0

// PressedAt is when key went down, for one that was pressed this frame.
func PressedAt(key int32) float64 {
	now := look.Seconds()
	if DownAt == nil {
		return now
	}
	return stamped(DownAt(key), now)
}

// stampedWithin is how old a press may be, in seconds, and still be this
// frame's. A slow phone may halt for some tenths of a second, and Rytme
// judges a stroke by its moment. What is older is no slow frame's: the
// platform has no moment for the key (then it is ages ago), or the app has
// been away since.
const stampedWithin = 1.0

// stamped is the moment when, if a press heard of now can be from then;
// else it is now.
func stamped(when, now float64) float64 {
	if when > now || when < now-stampedWithin {
		return now
	}
	return when
}

var (
	// fingers tells whether the platform hands over the fingers itself
	// (BeginFrame's taps); if not, the pointer is read from raylib.
	fingers bool
	// frameTaps are this frame's taps on the canvas.
	frameTaps []Tap
	// cameDown is what CameDown last gave, kept so that no frame makes a
	// new one.
	cameDown []rl.Vector2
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
func BeginFrame(taps func() []Tap) {
	readTaps(taps)
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		clickFrom = look.MousePos()
	}
	OnPianoAt = nil
}

func readTaps(taps func() []Tap) {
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
	for _, t := range came {
		t.At, t.When = onCanvas(t.At), stamped(t.When, now)
		frameTaps = append(frameTaps, t)
	}
	if len(frameTaps) > 0 {
		lastTap, lastTapAt = frameTaps[len(frameTaps)-1].At, now
	}
}

// onCanvas is where on the canvas a finger at p, in window pixels, lies.
func onCanvas(p rl.Vector2) rl.Vector2 {
	scale, o := look.ViewScale()
	return rl.NewVector2((p.X-o.X)/scale, (p.Y-o.Y)/scale)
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
	if len(Strikes(b)) > 0 {
		Click() // every button sounds as it goes down
		return true
	}
	return false
}

// Strikes are the presses on b this frame, each with its moment, for what
// makes a sound of its own and must know the time: Rytme's pads.
func Strikes(b Button) (at []float64) {
	if fingers {
		for _, t := range frameTaps {
			if rl.CheckCollisionPointRec(t.At, b.Rect) &&
				(OnPianoAt == nil || !OnPianoAt(t.At)) {
				at = append(at, t.When)
			}
		}
		return at
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) && !OnPiano &&
		!CtrlDown() &&
		rl.CheckCollisionPointRec(look.MousePos(), b.Rect) {
		at = append(at, PressedAt(Mouse))
	}
	return at
}

// CameDown are the points on the canvas where a finger came down this
// frame, for the piano: also one that is up again already. at is where the
// finger or the mouse is now, and fresh whether it came down since the frame
// before: that is the one where the platform gives no taps. A tap is never
// both. What it gives is lent till the next frame.
func CameDown(at rl.Vector2, fresh bool) []rl.Vector2 {
	cameDown = cameDown[:0]
	for _, t := range frameTaps {
		cameDown = append(cameDown, t.At)
	}
	if len(cameDown) == 0 && fresh {
		cameDown = append(cameDown, at)
	}
	return cameDown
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
