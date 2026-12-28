package sound

// UnpackAhead hands the recordings at paths to a thread of their own,
// which unpacks them one by one while the game goes on
// (ahead_tinyweb.go, ahead_other.go): unpacked when it was to be said,
// each took 5–16 ms of a frame on a phone. Each is taken with
// unpackedAhead, once.
//
// withSound: the thread makes the sound of each too (the piano's
// recordings, in the browser); without, only the recording is unpacked,
// and the sound is made when it is first played (the voice's lines).
func UnpackAhead(paths []string, withSound bool) {
	for _, p := range paths {
		unpackAhead(p, withSound)
	}
}

// kept are the recordings Keep has asked for that nobody has taken yet.
var kept = map[string]bool{}

// Keep has the recordings at paths unpacked and lying ready, the first
// first, and of those it was asked for before no others: they are thrown
// away. Unpacked, all the voice's lines would take ten times the memory
// their files do (2026-12-28), so only the few that may be said next are.
func Keep(paths []string) {
	want := map[string]bool{}
	for _, p := range paths {
		want[p] = true
	}
	for p := range kept {
		if !want[p] {
			delete(kept, p)
			dropAhead(p)
		}
	}
	for _, p := range paths {
		KeepAlso(p)
	}
}

// KeepAlso has one more recording lie ready, beside those Keep was asked
// for.
func KeepAlso(path string) {
	if !kept[path] {
		kept[path] = true
		unpackAhead(path, false)
	}
}
