//go:build !darwin && !android && !js && !tinyweb

package main

import "gehoer/internal/game"

// watchForUpdates is the Mac's (cmd/gehoer/newversion_mac.go); elsewhere there is none.
func watchForUpdates(*game.Platform) {}
