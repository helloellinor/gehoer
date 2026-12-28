//go:build !tinyweb

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"gehoer/internal/game"
	"gehoer/internal/rhythm"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The last bars struck in Rytme are kept in a file on the phone and the
// Mac, so that the output's delay can be read later, from what was played
// (docs/AUDIO.md). It is never sent anywhere, and only a trial writes it.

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

// keptMost is how many bars are kept: some thousand bytes in all.
const keptMost = 20

// keepBars gives what a bar is handed to, to be kept in the file at path,
// or nil when the app is no trial: nobody else's app writes one. playedOn
// adds what the bar was heard on.
//
// The platform is asked and the file is written on a thread of its own:
// the drawing thread only hands the bar over, and never waits, and the
// sound's has no part in it. When the writing does not keep up, the bar is
// let go.
func keepBars(path string, playedOn func(*kept)) func(rhythm.Result) {
	if game.Branch == "" { // built from main, or not by the scripts
		return nil
	}
	bars := make(chan rhythm.Result, 4)
	go func() {
		runtime.LockOSThread() // on Android it is joined to Java
		for r := range bars {
			k := kept{Time: time.Now().UTC().Truncate(time.Second),
				Version: game.Version, Output: "unknown",
				Underruns: -1, Result: r}
			playedOn(&k)
			if err := keep(path, k); err != nil {
				rl.TraceLog(rl.LogWarning,
					"GEHOER: rhythm.json: %s", err.Error())
			}
		}
	}()
	return func(r rhythm.Result) {
		select {
		case bars <- r:
		default:
		}
	}
}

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
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// written beside it first: the file is whole at every moment
	if err := os.WriteFile(path+".new", data, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

// macOutput names what a Mac plays on, by CoreAudio's codes: how it is
// joined to the Mac (kAudioDeviceTransportType…) and, for the Mac's own,
// which it is.
func macOutput(joined, source string) string {
	switch joined {
	case "bltn":
		if source == "hdpn" {
			return "wired"
		}
		return "speaker"
	case "blue", "blea":
		return "bluetooth"
	case "usb ":
		return "usb"
	case "hdmi", "dprt":
		return "screen"
	case "airp":
		return "airplay"
	}
	return "unknown"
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
