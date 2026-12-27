//go:build audiodebug

package sound

import "encoding/json"

// LogAudio writes one event of the audio debug build to the log, as a
// line of JSON that cmd/audioreport reads.
func LogAudio(event any) {
	line, err := json.Marshal(event)
	if err != nil {
		panic(err) // an event is numbers and words, nothing else
	}
	logLine(string(line))
}

// logLine takes the lines; a test puts its own here.
var logLine = writeLog
