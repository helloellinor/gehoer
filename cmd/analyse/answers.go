package main

// The game's two logs, one JSON line for each thing the player did. All
// that is said here about hearing is counted from them.
//
// Anyone may play as a guest, and so send a document with anything at
// all in it. So no line is counted before it is found sound: each number
// in it is one that the game can write. One that is not is passed over,
// and the page says how many were (logs.unread).

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"time"

	"gehoer/internal/drill"
	"gehoer/internal/files"
	"gehoer/internal/localization"
)

// The files the game keeps, by the names it gives them.
const (
	answersFile  = "svar.jsonl"
	tonesFile    = "bonus.jsonl"
	progressFile = "framgang.json"
)

// The most that is read of one log. A line is some 200 characters, and a
// year of an hour's play a day some 100 000 of them.
const (
	longestLine = 4 << 10
	mostLines   = 200_000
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
	Chosen int       `json:"chosen"` // -1: none, the time ran out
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

	// inBrowser is not in the log, but known from where the log lies
	// (devices.go).
	inBrowser bool
}

func (a answer) right() bool { return a.Shape == a.Chosen }

// date is the day of the answer on the player's own clock, or in UTC when
// that is not known (setClock).
func (a answer) date() string { return a.Time.Format("2006-01-02") }

// key tells answers apart, so that a log sent twice is counted once. No
// one gives two answers in the same nanosecond.
func (a answer) key() string {
	return fmt.Sprintf("%d/%d/%d", a.Time.UnixNano(), a.Kind, a.Shape)
}

func (a answer) from(device string) any {
	if a.Device == "" {
		a.Device = device
	}
	return a
}

// sound reports whether the game can have written the answer.
func (a answer) sound() bool {
	if a.Kind < 0 || a.Kind >= len(kindNames) {
		return false
	}
	shapes := shapeCount(a.Kind)
	return a.Shape >= 0 && a.Shape < shapes &&
		a.Chosen >= -1 && a.Chosen < shapes &&
		soundStyle(a.Style) && soundRoot(a.Root) &&
		a.Millis >= 0 && a.Replays >= 0 &&
		soundTime(a.Time) && soundTones(a.Midi...)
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

func (r toneRound) from(device string) any {
	if r.Device == "" {
		r.Device = device
	}
	return r
}

// sound reports whether the game can have written the round.
func (r toneRound) sound() bool {
	switch r.Result {
	case "stjerne", "sein", "feil", "hoppa":
	default:
		return false
	}
	return r.Shape >= 0 && r.Shape < shapeCount(kindInterval) &&
		soundStyle(r.Style) && soundRoot(r.Root) && r.Millis >= 0 &&
		soundTime(r.Time) && soundTones(r.Midi, r.Played) &&
		noteName(r.Tone) &&
		// the game takes no letter that leads away from every name
		slices.ContainsFunc(localization.Languages,
			func(l *localization.Language) bool {
				return l.IsNamePrefix(r.Typed)
			})
}

func soundStyle(style int) bool {
	return style >= 0 && style < len(styleNames)
}

// soundRoot has room for far more than the piano, whose highest C is 56.
func soundRoot(root int) bool { return root >= 0 && root < 100 }

// soundTones takes the numbers that MIDI has, and as many of them as a
// scale with room to spare.
func soundTones(midi ...int) bool {
	for _, m := range midi {
		if m < 0 || m > 127 {
			return false
		}
	}
	return len(midi) <= 16
}

// soundTime takes times from before there was a game until two days from
// now, for a clock that is wrong or far to the east. Each day gets a bar
// on the page, so a year 9999 must not be let in.
func soundTime(t time.Time) bool {
	first := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	return t.After(first) && time.Until(t) < 48*time.Hour
}

// noteName reports whether the game calls any tone this, in any of its
// languages.
func noteName(name string) bool {
	for _, l := range localization.Languages {
		if _, ok := l.AllNoteNames()[name]; ok {
			return true
		}
	}
	return false
}

// shapeCount is how many shapes the game has of a kind.
func shapeCount(kind int) int { return len(drill.Shapes[kind]) }

func init() { drill.BuildShapes() }

// readLines reads a log from disk that another program of ours writes.
// One that is not there has no lines, and a line that can't be read is
// left out.
func readLines[T any](path string) []T {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var out []T
	for line := range files.ReadableLines(string(data)) {
		var v T
		if json.Unmarshal([]byte(line), &v) == nil {
			out = append(out, v)
		}
	}
	return out
}

// logLine is a line in either of the game's logs.
type logLine interface {
	sound() bool            // the game can have written it
	key() string            // tells it from all others
	from(device string) any // itself, with the device if it had none
}

// parseLog reads one of the game's logs, packed or not (internal/files/
// packed.go), and tells how many of its lines could not be counted. A
// damaged piece is one line, though it had many.
func parseLog[T logLine](data []byte) (lines []T, unread int) {
	n := 0
	for text, err := range files.LogLines(string(data)) {
		n++
		var line T
		if err != nil || n > mostLines || len(text) > longestLine ||
			json.Unmarshal([]byte(text), &line) != nil ||
			!line.sound() {
			unread++
			continue
		}
		lines = append(lines, line)
	}
	return lines, unread
}
