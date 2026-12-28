//go:build android

package main

// It has a file of its own because of cgo: one that gives a function to C
// may have no C code of its own.

import "C"

// leaving is what the game wants called when the player leaves the app
// (game.Platform.OnLeave), or nil.
var leaving func()

// gehoerLeaving is called on the game's thread, as Android tells of it
// (onCommand in main_android.go). The thread then stands still until the
// player is back; Go's others go on.
//
//export gehoerLeaving
func gehoerLeaving() {
	if leaving != nil {
		leaving()
	}
}
