//go:build tinyweb

package game

import (
	"gehoer/internal/look"
	_ "unsafe"
) // for go:linkname (gcCount)

// In the browser built with TinyGo the page calls a frame when the
// screen is ready for one (web/wasm/glue.c): the loop only keeps
// the frame for it to call. A loop of its own would hold the page.

// busy is used by the other web build's loop only (loop_js.go).
var busy func() bool

var frameNow func()

func loop(frame func()) { frameNow = frame }

// gehoerFrame draws one frame, called by the page.
//
//export gehoer_frame
func gehoerFrame() {
	look.Part("pictures")
	look.RunLater() // pictures waiting to be made (baked.go)
	look.Part("frame")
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
