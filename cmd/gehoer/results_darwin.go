//go:build !tinyweb

package main

/*
#cgo LDFLAGS: -framework CoreAudio
#include <CoreAudio/CoreAudio.h>

static unsigned ask(AudioObjectID of, unsigned what, unsigned where) {
	AudioObjectPropertyAddress a = {what, where, 0};
	unsigned v = 0, n = sizeof v;
	return AudioObjectGetPropertyData(of, &a, 0, NULL, &n, &v) ? 0 : v;
}

// playingOn tells what the Mac plays on: how the output is joined to it,
// and which of its own two it is, the speakers or the socket.
static void playingOn(unsigned *joined, unsigned *source) {
	AudioObjectID d = ask(kAudioObjectSystemObject,
		kAudioHardwarePropertyDefaultOutputDevice,
		kAudioObjectPropertyScopeGlobal);
	*joined = ask(d, kAudioDevicePropertyTransportType,
		kAudioObjectPropertyScopeGlobal);
	*source = ask(d, kAudioDevicePropertyDataSource,
		kAudioObjectPropertyScopeOutput);
}
*/
import "C"

import (
	"path/filepath"

	"gehoer/internal/files"
	"gehoer/internal/game"
)

// keepResults has the bars struck in Rytme kept on this Mac, when the app
// is a trial, in a folder of their own beside what is saved: they are no
// part of the save, nor of its copies (internal/drill, copies.go).
func keepResults(p *game.Platform) {
	dir, err := files.SavedDir()
	if err != nil {
		return
	}
	path := filepath.Join(dir, "gehoer", "measured", "rhythm.json")
	p.KeepResult = keepBars(path, func(k *kept) {
		var joined, source C.uint
		C.playingOn(&joined, &source)
		k.Output = macOutput(fourLetters(uint32(joined)),
			fourLetters(uint32(source)))
	})
}

// fourLetters is a code of CoreAudio's as it is written: four letters in
// one number.
func fourLetters(code uint32) string {
	return string([]byte{byte(code >> 24), byte(code >> 16),
		byte(code >> 8), byte(code)})
}
