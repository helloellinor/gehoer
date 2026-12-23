package sound

// handed are the recordings already given to the thread that unpacks
// them, by path.
var handed = map[string]bool{}

// UnpackAhead hands the recordings at paths to a thread of their own,
// which unpacks them one by one while the game goes on
// (ahead_tinyweb.go): unpacked when it was to be said, each took
// 5–16 ms of a frame on a phone. Only the browser has that thread;
// elsewhere each is unpacked when it is first played (ahead_other.go).
//
// A recording is handed over once. The page fetches the voice in two
// rounds (web/wasm/platform.js) and asks for the whole language after
// each, and a second copy would be unpacked and never used.
//
// withSound: the thread makes the sound of each too (the piano's
// recordings); without, only the recording is unpacked, and the sound is
// made when it is first played (the voice's lines, most never said).
func UnpackAhead(paths []string, withSound bool) {
	for _, p := range paths {
		if !handed[p] {
			handed[p] = true
			unpackAhead(p, withSound)
		}
	}
}
