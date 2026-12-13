//go:build js && !touch

package main

import (
	"syscall/js"

	"gehoer/internal/game"
)

// fingers has no fingers to follow with mouse and keyboard; it takes the
// right clicks from the page instead (game.RightClicks).
func fingers() {
	game.RightClicks = func() int {
		n := js.Global().Get("gehoerHogreklikk").Int()
		js.Global().Set("gehoerHogreklikk", 0)
		return n
	}
}
