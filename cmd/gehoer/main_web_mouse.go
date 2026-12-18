//go:build js && !touch

package main

import (
	"gehoer/internal/control"
	"syscall/js"
)

// fingers has no fingers to follow with mouse and keyboard; it takes the
// right clicks from the page instead (game.RightClicks).
func fingers() {
	control.RightClicks = func() int {
		n := js.Global().Get("gehoerHogreklikk").Int()
		js.Global().Set("gehoerHogreklikk", 0)
		return n
	}
}
