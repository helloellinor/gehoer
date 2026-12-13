//go:build js

package game

import (
	"syscall/js"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// busy tells whether sound is playing or due, so every frame is drawn on
// time with it (Run sets it).
var busy = func() bool { return false }

// frameTimes is how long Go took over each frame it worked out, in ms,
// until a test fetches them (gehoerStode, answerkey_js.go)
var (
	frameTimes []float64
	frameCalls []int // calls into raylib each of those frames
	perf       = js.Global().Get("performance")
)

// awake is how long every frame is drawn after a press or a key, in
// seconds: an answer is shown in the very frame it is given.
const awake = 2.0

// loop hands frame to the browser, which calls it once per frame. The
// browser keeps the pace; a frame rate target would make raylib spin in a
// busy wait at the end of every frame.
//
// Go's own collector keeps the heap at a few megabytes (measured
// 2026-12-07): a collection forced every second only added a long frame
// a second.
//
// Resting: when nothing has been pressed for a while and no sound plays,
// the frame is still worked out, but drawn only if it differs from the
// last one drawn. Every call that draws is marked in a fingerprint
// (rl.Fingerprint); while gehoerKvil is set the page lets nothing onto the
// canvas (web/index.html), and the browser shows the last picture with no
// work for the computer's graphics. A frame that does differ while
// resting wakes the loop, and is drawn in the next, counted in
// gehoerSeine. A still one sets gehoerSov, and the page wakes the loop
// for a look every SJEKK ms (web/index.js), or at once on a press, a key
// or a new size: something that begins to move by itself shows up to
// that late. gehoerKvilAv turns resting off, for measuring.
func loop(frame func()) {
	rl.SetTargetFPS(0)
	first := true
	page := js.Global()
	var (
		frameNo   int
		until     float64 // every frame is drawn until then
		lastDrawn uint64  // the fingerprint of the last frame drawn
		lastInput = -1.0  // the page's count of presses and keys
		late      int
		asleep    bool // gehoerSov as last set
	)
	rl.SetMain(func() {
		frameNo++
		page.Set("gehoerRamme", frameNo)
		now := rl.GetTime()
		n := page.Get("gehoerInndata").Float()
		if n != lastInput || busy() {
			lastInput = n
			until = max(until, now+awake)
		}
		rest := now >= until && !page.Get("gehoerKvilAv").Truthy()
		page.Set("gehoerKvil", rest)
		// resting, the page wakes the loop only now and then
		// (gehoerSov, web/index.js): each frame woken is worked out
		sleeping := false
		rl.FingerprintStart()
		// the page's clock: Go's own gave 36 ms for frames the page
		// drew 75 a second of
		t0, k0 := perf.Call("now").Float(), rl.CallCount()
		frame()
		if len(frameTimes) < 4096 { // for gehoerStode (answerkey_js.go)
			ms := perf.Call("now").Float() - t0
			frameTimes = append(frameTimes, ms)
			frameCalls = append(frameCalls, rl.CallCount()-k0)
		}
		switch a := rl.Fingerprint(); {
		case !rest:
			lastDrawn = a
		case a != lastDrawn:
			until = now + 1 // it moves: draw it from the next frame
			late++
			page.Set("gehoerSeine", late)
		default:
			sleeping = true // still: sleep until the next look
		}
		if sleeping != asleep {
			page.Set("gehoerSov", sleeping)
			asleep = sleeping
		}
		if first {
			// the page takes its loading picture away
			page.Call("gehoerKlar")
			first = false
		}
	})
}
