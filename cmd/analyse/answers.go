package main

// The game's two logs, one JSON line for each thing the player did. All
// that is said here about hearing is counted from them.

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"gehoer/internal/files"
)

// The files the game keeps, by the names it gives them.
const (
	answersFile  = "svar.jsonl"
	tonesFile    = "bonus.jsonl"
	progressFile = "framgang.json"
)

// answer is one line of svar.jsonl: a question, and the answer to it.
// The fields are those of drill.AnswerRecord, where the game writes
// them.
//
// Kind is what was asked for (kindNames), Shape which one was played,
// and Chosen which one the player took it for. Style is how the tones
// were played (styleNames).
type answer struct {
	Time   time.Time `json:"time"`
	Kind   int       `json:"kind"`
	Shape  int       `json:"shape"`
	Chosen int       `json:"chosen"`
	Style  int       `json:"style"`
	// Root is where the root stands on the staff, counted in steps: 28
	// is middle C, 29 the D above it.
	Root    int `json:"root"`
	Millis  int `json:"millis"`  // of thinking, after the tones
	Replays int `json:"replays"` // times it was played again
	// Source is where in the game it was: leksjon, spel, fri,
	// repetisjon or weeklyTest.
	Source string `json:"source"`
	// Device is telefon or mac. The game says telefon where there is a
	// touch screen and mac everywhere else, also in a browser.
	Device string `json:"device,omitempty"`
	Midi   []int  `json:"midi,omitempty"`
}

func (a answer) right() bool { return a.Shape == a.Chosen }

// date is the day of the answer on the clock it was written by, which
// is the player's own (UTC in the browser until 2026-12-22).
func (a answer) date() string { return a.Time.Format("2006-01-02") }

// key tells answers apart, so that a log sent twice is counted once. No
// one gives two answers in the same nanosecond.
func (a answer) key() string {
	return fmt.Sprintf("%d/%d/%d", a.Time.UnixNano(), a.Kind, a.Shape)
}

func (a answer) written() time.Time { return a.Time }

func (a answer) from(device string) any {
	if a.Device == "" {
		a.Device = device
	}
	return a
}

// toneRound is one line of bonus.jsonl: the round after an answer, where
// the player gives the name of the tone that was not written on the
// staff. The fields are those of drill.BonusRecord.
type toneRound struct {
	Time  time.Time `json:"time"`
	Shape int       `json:"shape"`
	Style int       `json:"style"`
	Root  int       `json:"root"`
	Tone  string    `json:"tone"`  // its name, in the game's language
	Typed string    `json:"typed"` // the name the player gave
	// Result is stjerne (right and in time), sein (right, too late for
	// a star), feil (wrong) or hoppa (no name given).
	Result string `json:"result"`
	Millis int    `json:"millis"`
	Device string `json:"device,omitempty"`
	Input  string `json:"input,omitempty"`
	Midi   int    `json:"midi,omitempty"`
	Played int    `json:"played,omitempty"`
}

func (r toneRound) key() string {
	return fmt.Sprintf("%d/%d/%s", r.Time.UnixNano(), r.Shape, r.Tone)
}

func (r toneRound) written() time.Time { return r.Time }

func (r toneRound) from(device string) any {
	if r.Device == "" {
		r.Device = device
	}
	return r
}

// readLines reads a log from disk. One that is not there has no lines.
func readLines[T any](path string) []T {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return parseLines[T](data)
}

// parseLines reads a log's lines, packed or not (internal/files/
// packed.go). A line that can't be read is left out.
func parseLines[T any](data []byte) []T {
	var out []T
	for line := range files.ReadableLines(string(data)) {
		var v T
		if json.Unmarshal([]byte(line), &v) == nil {
			out = append(out, v)
		}
	}
	return out
}
