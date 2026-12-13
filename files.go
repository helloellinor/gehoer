//go:build !android && !js

// Package gehoer holds the files built into the program where it has no
// folder of its own to read them from (files_android.go, files_js.go).
// Elsewhere the game reads its files from the folder it runs in, and
// nothing is built in.
package gehoer
