//go:build !tinyweb

package game

import (
	"sync/atomic"
	"time"
	"unsafe"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// awake is how long every frame is drawn after a press, a key or a
// sound, in seconds.
const awake = 2.0

// lookEvery is how often a resting window draws a frame to see whether
// anything moves by itself. A look on the Mac reads the whole Retina
// picture back (screenPrint), some 25 ms, so it looks only now and
// then: what begins to move by itself shows up to a quarter of a
// second late.
const lookEvery = 250 * time.Millisecond

// resting is set while the window rests: a frame then stands until an
// event or the next look, which the freeze watch must not take for a
// freeze (freezewatch.go).
var resting atomic.Bool

// loop runs frame once per frame until the window closes. needed tells
// whether the game must have every frame, pressed or not.
//
// Resting, on the Mac: when nothing has been pressed for awake seconds
// and no sound plays, raylib waits for an event at the end of a frame in
// place of drawing the next. A key or the mouse wakes it at once; a
// clock wakes it every lookEvery to draw one frame, and when that frame
// differs from the one the rest began with (screenPrint) the window is
// awake again for a second. The game's timers run on those looks too.
func loop(needed func() bool, frame func()) {
	if !canIdle {
		for !rl.WindowShouldClose() {
			frame()
		}
		return
	}
	var (
		until float64 // every frame is drawn until then
		still uint64  // the picture the rest began with
	)
	go func() {
		for range time.Tick(lookEvery) {
			if resting.Load() {
				wake()
			}
		}
	}()
	for !rl.WindowShouldClose() {
		now := look.Seconds()
		// the Mac's window also wakes the wait now and then with no
		// press in it: only a press counts (pressing)
		if pressing() || needed() {
			until = max(until, now+awake)
		}
		if now < until {
			if resting.Load() {
				rl.DisableEventWaiting()
				resting.Store(false)
			}
			beforeShow = nil
			frame()
			continue
		}
		// resting, or about to: the frame's picture is taken before it
		// is shown
		var print uint64
		beforeShow = func() { print = screenPrint() }
		frame()
		switch {
		case !resting.Load():
			still = print
			rl.EnableEventWaiting()
			resting.Store(true)
		case print != still:
			// it moves by itself: draw every frame for a second
			rl.DisableEventWaiting()
			resting.Store(false)
			until = now + 1
		}
	}
}

// pressing tells whether the player does anything this frame: the
// mouse moves or turns its wheel, a button or a key is down.
func pressing() bool {
	if d := rl.GetMouseDelta(); d.X != 0 || d.Y != 0 ||
		rl.GetMouseWheelMove() != 0 {
		return true
	}
	for b := rl.MouseButtonLeft; b <= rl.MouseButtonMiddle; b++ {
		if rl.IsMouseButtonDown(b) {
			return true
		}
	}
	for k := int32(32); k <= 348; k++ {
		if rl.IsKeyDown(k) {
			return true
		}
	}
	return false
}

// screenPrint is a fingerprint of the picture about to be shown: the
// same picture, the same number.
func screenPrint() uint64 {
	img := rl.LoadImageFromScreen()
	defer rl.UnloadImage(img)
	n := int(img.Width) * int(img.Height) * 4 / 8
	if n == 0 || img.Data == nil {
		return 0
	}
	words := unsafe.Slice((*uint64)(img.Data), n)
	h := uint64(14695981039346656037)
	for _, w := range words {
		h = (h ^ w) * 1099511628211
	}
	return h
}

// inBackground does f on a thread of its own.
func inBackground(f func()) { go f() }
