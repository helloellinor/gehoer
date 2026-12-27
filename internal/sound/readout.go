//go:build audiodebug

package sound

import "strconv"

// Readout is how Android plays the game's sound just now, as AAudio tells
// it: for finding what makes it crackle (docs/AUDIO.md). Only the audio
// debug build has it.
type Readout struct {
	// Opens is how many streams have been opened since the start. The
	// underruns are counted anew in each.
	Opens int `json:"opens"`
	// Opened is why this one was: at the start, or again.
	Opened string `json:"opened"`

	// Underruns is AAudio's getXRunCount: how many times the stream has
	// run dry.
	Underruns int `json:"underruns"`

	// Buffer is how many frames are kept filled, Capacity the most there
	// is room for.
	Buffer   int `json:"buffer"`
	Capacity int `json:"capacity"`
	// Callback is how many frames each callback was set to ask for, 0
	// when that is left to Android; Largest the most one has asked for.
	Callback int `json:"callback"`
	Largest  int `json:"largest_callback"`
	Burst    int `json:"burst"` // what the phone takes at a time

	Mode   string `json:"mode"` // AAudio's performance mode
	Rate   int    `json:"rate"`
	State  int    `json:"state"`  // aaudio_stream_state_t; 4 is started
	Output string `json:"output"` // where it sounds: speaker, bluetooth …
	Beats  int    `json:"beats"`  // callbacks since the start
}

// OutputType asks Android for the type of the output with an id
// (AudioDeviceInfo.getType). cmd/gehoer sets it; nil knows none.
var OutputType func(id int) int

// readoutOf reads the numbers of gehoer_audio_readout, in its order
// (cmd/patchraylib/native/readout.h).
func readoutOf(n [readoutFields]int) Readout {
	r := Readout{Opens: n[0], Opened: openedName(n[1]), Underruns: n[2],
		Buffer: n[3], Capacity: n[4], Callback: n[5], Largest: n[6],
		Burst: n[7], Mode: modeName(n[8]), Rate: n[9], State: n[10],
		Output: "unknown", Beats: n[12]}
	if OutputType != nil {
		r.Output = outputName(OutputType(n[11]))
	}
	return r
}

const readoutFields = 13

func openedName(why int) string {
	switch why {
	case 0:
		return "start"
	case 1:
		return "reroute"
	case 2:
		return "resume"
	}
	return strconv.Itoa(why)
}

// modeName names an aaudio_performance_mode_t.
func modeName(mode int) string {
	switch mode {
	case 10:
		return "none"
	case 11:
		return "power_saving"
	case 12:
		return "low_latency"
	}
	return strconv.Itoa(mode)
}

// outputName names an AudioDeviceInfo.TYPE_…, those a phone plays on.
func outputName(kind int) string {
	switch kind {
	case 2, 24: // the built-in speaker, and it turned down for safety
		return "speaker"
	case 3, 4, 5: // a headset, headphones, a line out
		return "wired"
	case 7, 8, 26, 27, 30: // SCO, A2DP, and the three of LE Audio
		return "bluetooth"
	case 11, 12, 22: // a device, an accessory, a headset
		return "usb"
	}
	return "type_" + strconv.Itoa(kind)
}
