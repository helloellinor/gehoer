//go:build !tinyweb && !js

package sound

import rl "github.com/gen2brain/raylib-go/raylib"

// UnpackAhead unpacks recordings on a thread of their own in the
// browser built with TinyGo (ahead_tinyweb.go); elsewhere each is
// unpacked when it is first said, as before.
func UnpackAhead(paths []string, withSound bool) {}

// aheadThread: recordings are unpacked on a thread of their own.
const aheadThread = false

func unpackedAhead(path string) (w rl.Wave, s rl.Sound, ok bool) {
	return w, s, false
}
