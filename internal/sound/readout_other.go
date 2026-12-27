//go:build audiodebug && !android

package sound

import "log"

// Only Android has AAudio. The rest of the audio debug build runs
// elsewhere too, so that it can be tested without a phone.

// ReadAudio reads nothing here.
func ReadAudio() (r Readout, ok bool) { return r, false }

// StreamsOpened is none here.
func StreamsOpened() int { return 0 }

func writeLog(line string) { log.Print("GehoerAudio: ", line) }
