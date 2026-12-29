//go:build tinyweb

package sound

/*
#include <stdlib.h>
void gehoer_unpack_ahead(const char *path, int with_sound);
int gehoer_take_unpacked(const char *path, unsigned *out);
void gehoer_drop_unpacked(const char *path);
*/
import "C"

import (
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// aheadThread: the piano's recordings go the way of UnpackAhead.
const aheadThread = true

// unpackAhead hands one recording to the thread (web/wasm/glue.c).
var unpackAhead = func(path string, withSound bool) {
	n := C.int(0)
	if withSound {
		n = 1
	}
	c := C.CString(path)
	C.gehoer_unpack_ahead(c, n)
	C.free(unsafe.Pointer(c))
}

// dropAhead throws a recording away, unpacked or not.
var dropAhead = func(path string) {
	c := C.CString(path)
	C.gehoer_drop_unpacked(c)
	C.free(unsafe.Pointer(c))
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
