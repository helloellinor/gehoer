//go:build audiodebug && !android

package sound

import (
	"log"
	"time"
)

// Only Android has AAudio. The rest of the audio debug build runs
// elsewhere too, so that it can be tested without a phone.

// ReadAudio reads nothing here.
func ReadAudio() (r Readout, ok bool) { return r, false }

// StreamsOpened is none here.
func StreamsOpened() int { return 0 }

// Callbacks is none here.
func Callbacks() int { return 0 }

func now() int64 { return time.Now().UnixNano() }

func nextFrameDue() (at int64, ok bool) { return 0, false }

func writeLog(line string) { log.Print("GehoerAudio: ", line) }
