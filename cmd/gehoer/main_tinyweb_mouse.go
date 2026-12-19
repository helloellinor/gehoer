//go:build tinyweb && !touch

package main

// fingerBuild: the game is laid out for a mouse and keys here.
const fingerBuild = false

// fingers gives the platform nothing with a mouse. It takes any, not
// *game.Platform, so this file imports nothing: CI's wasip1 vet leaves
// out every file with C, and this is all it has left to build.
func fingers(any) {}
