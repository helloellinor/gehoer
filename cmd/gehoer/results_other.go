//go:build !darwin && !android && !tinyweb

package main

import "gehoer/internal/game"

// keepResults keeps nothing: the game is measured on the Mac and the phone.
func keepResults(*game.Platform) {}
