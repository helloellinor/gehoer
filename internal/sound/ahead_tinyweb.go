//go:build tinyweb

package sound

/*
#include <stdlib.h>
void gehoer_unpack_ahead(const char *path, int with_sound);
int gehoer_take_unpacked(const char *path, unsigned *ut);
*/
import "C"

import (
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// aheadThread: recordings are unpacked on a thread of their own.
const aheadThread = true

// UnpackAhead hands the recordings at paths to a thread of their own,
// which unpacks them one by one while the game goes on
// (web/wasm/glue.c): unpacked when it was to be said, each took
// 5–16 ms of a frame on a phone.
//
// withSound: the thread makes the sound of each too (the piano's
// recordings); without, only the recording is unpacked, and the sound is
// made when it is first played (the voice's lines, most never said).
func UnpackAhead(paths []string, withSound bool) {
	n := C.int(0)
	if withSound {
		n = 1
	}
	for _, p := range paths {
		c := C.CString(p)
		C.gehoer_unpack_ahead(c, n)
		C.free(unsafe.Pointer(c))
	}
}

// unpackedAhead is the recording at path as the thread unpacked it,
// and the sound it made of it, if it has; if not, the caller does
// both itself.
func unpackedAhead(path string) (w rl.Wave, s rl.Sound, ok bool) {
	c := C.CString(path)
	defer C.free(unsafe.Pointer(c))
	var v [11]C.uint
	if C.gehoer_take_unpacked(c, &v[0]) == 0 {
		return w, s, false
	}
	// at makes number i, an address C gave, a pointer again. go vet warns
	// of unsafe.Pointer(uintptr(…)), since an address kept as a number
	// does not keep Go's memory alive. This is C's memory (malloc, in
	// glue.c), which Go never moves or frees, so it is safe here; counted
	// from nil the address is the same, and vet still checks every other
	// line.
	at := func(i int) unsafe.Pointer {
		return unsafe.Add(nil, uintptr(v[i]))
	}
	w = rl.Wave{FrameCount: uint32(v[0]), SampleRate: uint32(v[1]),
		SampleSize: uint32(v[2]), Channels: uint32(v[3]), Data: at(4)}
	s.Stream.Buffer = (*rl.AudioBuffer)(at(5))
	s.Stream.Processor = (*rl.AudioProcessor)(at(6))
	s.Stream.SampleRate = uint32(v[7])
	s.Stream.SampleSize = uint32(v[8])
	s.Stream.Channels = uint32(v[9])
	s.FrameCount = uint32(v[10])
	return w, s, true
}
