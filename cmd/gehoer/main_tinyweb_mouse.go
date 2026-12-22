//go:build tinyweb && !touch

package main

import "gehoer/internal/game"

// fingerBuild: the game is laid out for a mouse and keys here.
const fingerBuild = false

// fingers gives the platform nothing with a mouse.
func fingers(*game.Platform) {}
