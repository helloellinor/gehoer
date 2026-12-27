//go:build audiodebug

package sound

/*
#cgo LDFLAGS: -llog
#include <android/log.h>
#include <stdlib.h>

// in raylib's copy for Android (cmd/patchraylib/native/readout.h)
extern int gehoer_audio_readout(int *out);
extern int gehoer_audio_opens(void);
extern int gehoer_audio_beats(void);
extern long long gehoer_audio_due(void);
extern long long gehoer_audio_now(void);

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

// Callbacks is Readout.Beats alone, which costs next to nothing.
func Callbacks() int { return int(C.gehoer_audio_beats()) }

// now is Android's clock in ns, the one its taps and its sound go by.
func now() int64 { return int64(C.gehoer_audio_now()) }

// nextFrameDue is when the frame raylib mixes next will be heard, on
// now's clock. ok is false while AAudio cannot tell, as just after a
// stream is opened.
func nextFrameDue() (at int64, ok bool) {
	at = int64(C.gehoer_audio_due())
	return at, at != 0
}

// writeLog writes a line to the phone's log, under GehoerAudio.
func writeLog(line string) {
	c := C.CString(line)
	defer C.free(unsafe.Pointer(c))
	C.write_log(c)
}
