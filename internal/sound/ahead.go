package sound

import "slices"

// UnpackAhead hands the recordings at paths to a thread of their own,
// which unpacks them one by one while the game goes on
// (ahead_tinyweb.go, ahead_other.go): unpacked when it was to be said,
// each took 5–16 ms of a frame on a phone. Each is taken with
// unpackedAhead, once.
//
// withSound: the thread makes the sound of each too, which is several
// times the recording in size; without, only the recording is unpacked, and
// the sound is made when it is first played.
func UnpackAhead(paths []string, withSound bool) {
	for _, p := range paths {
		unpackAhead(p, withSound)
	}
}

// kept are the recordings KeepAlso has asked for that nobody has taken yet,
// and whether with their sound.
var kept = map[string]bool{}

// KeepOnly throws away the recordings KeepAlso was asked for that are not
// among paths. Unpacked, all the voice's lines would take ten times the
// memory their files do (2026-12-28), so only the few that may be said next
// are.
func KeepOnly(paths []string) {
	for p := range kept {
		if !slices.Contains(paths, p) {
			delete(kept, p)
			dropAhead(p)
		}
	}
}

// KeepAlso has the recording at path unpacked and lying ready; withSound as
// for UnpackAhead. One that lies there otherwise is unpacked anew.
func KeepAlso(path string, withSound bool) {
	had, ok := kept[path]
	if ok && had == withSound {
		return
	}
	if ok {
		dropAhead(path)
	}
	kept[path] = withSound
	unpackAhead(path, withSound)
}
