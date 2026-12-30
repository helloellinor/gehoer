//go:build !darwin && !android && !tinyweb

package main

import "gehoer/internal/game"

// timePresses does nothing here: the frame's own time is all there is.
func timePresses(*game.Platform) {}
