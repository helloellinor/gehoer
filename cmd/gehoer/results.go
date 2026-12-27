package main

import (
	"encoding/json"
	"os"
	"time"

	"gehoer/internal/rhythm"
)

// The last bars struck in Rytme are kept in a file on the phone, so that
// the output's delay can be read with a cable later, from what was played
// without one (docs/AUDIO.md). It is never sent anywhere.

// kept is a bar as the file has it: how it was struck, and on what.
type kept struct {
	Time    time.Time `json:"time"`
	Version string    `json:"version"`
	Output  string    `json:"output"` // speaker, bluetooth …
	// Underruns is how many times stream number Stream has run dry since
	// it was opened; -1 when the phone did not tell.
	Underruns int `json:"underruns"`
	Stream    int `json:"stream"`
	rhythm.Result
}

// keptMost is how many bars are kept.
const keptMost = 20

// keep adds k to the bars in the file at path, and lets the oldest go. A
// file that cannot be read is begun anew.
func keep(path string, k kept) error {
	var all []kept
	if data, err := os.ReadFile(path); err == nil {
		if json.Unmarshal(data, &all) != nil {
			all = nil
		}
	}
	all = append(all, k)
	all = all[max(0, len(all)-keptMost):]
	data, err := json.MarshalIndent(all, "", " ")
	if err != nil {
		return err
	}
	// written beside it first: the file is whole at every moment
	if err := os.WriteFile(path+".new", data, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

// outputKind names an AudioDeviceInfo.TYPE_…, those a phone plays on.
func outputKind(kind int) string {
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
	return "unknown"
}
