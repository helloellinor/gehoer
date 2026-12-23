//go:build !tinyweb

package sound

import rl "github.com/gen2brain/raylib-go/raylib"

// unpackAhead does nothing here: there is no such thread. It is a
// variable so that a test can see what is handed over.
var unpackAhead = func(path string, withSound bool) {}

// aheadThread: recordings are unpacked on a thread of their own.
const aheadThread = false

func unpackedAhead(path string) (w rl.Wave, s rl.Sound, ok bool) {
	return w, s, false
}
