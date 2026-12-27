//go:build audiodebug

package sound

/*
#cgo LDFLAGS: -llog
#include <android/log.h>
#include <stdlib.h>

// in raylib's copy for Android (cmd/patchraylib/native/readout.h)
extern int gehoer_audio_readout(int *out);
extern int gehoer_audio_opens(void);

static void write_log(const char *line) {
	__android_log_write(ANDROID_LOG_INFO, "GehoerAudio", line);
}
*/
import "C"

import "unsafe"

// ReadAudio reads the stream now open. ok is false when there is none, or
// it is just being opened again; it never waits.
func ReadAudio() (r Readout, ok bool) {
	var out [readoutFields]C.int
	if C.gehoer_audio_readout(&out[0]) == 0 {
		return r, false
	}
	var n [readoutFields]int
	for i, v := range out {
		n[i] = int(v)
	}
	return readoutOf(n), true
}

// StreamsOpened is Readout.Opens alone, which costs next to nothing.
func StreamsOpened() int { return int(C.gehoer_audio_opens()) }

// writeLog writes a line to the phone's log, under GehoerAudio.
func writeLog(line string) {
	c := C.CString(line)
	defer C.free(unsafe.Pointer(c))
	C.write_log(c)
}
