//go:build tinyweb

package game

import (
	"gehoer/internal/bake"
	"gehoer/internal/stopwatch"
	_ "unsafe"
) // for go:linkname (gcCount)

var frameNow func()

// loop keeps frame for the page, which asks for every frame the screen
// shows; what the game needs is no question there.
func loop(_ func() bool, frame func()) { frameNow = frame }

// gehoerFrame draws one frame, called by the page.
//
//export gehoer_frame
func gehoerFrame() {
	stopwatch.Part("pictures")
	bake.RunLater() // pictures waiting to be made
	stopwatch.Part("frame")
	if frameNow != nil {
		frameNow()
	}
}

//go:linkname gcCount runtime.poolGCCount
func gcCount() uint32

// gehoerGC is how many times memory has been collected, for measuring
// (web/wasm/glue.c): a slow frame with a collection in it.
//
//export gehoer_gc
func gehoerGC() uint32 { return gcCount() }

// inBackground does f at once: the program has one thread there. Nothing
// asks for it, for the page itself keeps the account (web/account.js).
func inBackground(f func()) { f() }
