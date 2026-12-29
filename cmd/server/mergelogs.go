package main

// Joining the logs of two devices on one account.
//
// A log is a file of JSON lines that only grows, one line per answer
// (internal/drill/cards.go). Two devices that were in step and then
// played apart have the same lines first, and then each its own. The
// joined log is every line that either has, once:
//
//	phone    1 2 3 5
//	laptop   1 2 4
//	joined   1 2 3 4 5
//
// A line holds the exact time of its answer and the tones played, so
// two lines that are the same, letter for letter, are the same answer.
// That is why no line needs a number of its own, and why joining twice
// changes nothing.
//
// A log may lie packed (internal/files/packed.go). It is read as if it
// were not, and the joined log is packed when either was: whole, it might
// be too large for the browser it goes back to. A packed piece that is
// damaged is a line that can't be read, and is kept as such.

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"
	"time"

	saved "gehoer/internal/files"
	"gehoer/internal/praise"
)

// logLine is one line of a log, and of what it says only what the
// merge asks for: an answer (svar.jsonl) has a shape and what was
// chosen, a hidden-tone round (bonus.jsonl) has a result.
type logLine struct {
	text string
	// readable is whether the line is JSON with a time. One that is not,
	// cut short when a browser closed, say, is kept all the same.
	readable bool
	// at is when the answer was given; for a line that can't be read,
	// when the last readable one above it was, so that it stays below it.
	// It has the offset that the line was written with, which is that of
	// the clock the device went by.
	at time.Time
	// day is the date as the line itself writes it, YYYY-MM-DD: the day
	// that device counted it as. Another may have counted the same
	// moment as another day. The browser's game went by UTC until
	// 2026-12-22 (its lines end in Z), and goes by the player's own
	// clock since; and players travel. So two days of different clocks
	// must not be compared as dates alone (mergestreak.go).
	day   string
	right bool // the shape played was the one chosen
	star  bool // the hidden tone was named in time
	// points is the least that it is sure to have given (leastPoints)
	points int
}

// maxLogLines is the most lines of one log that are merged. A line takes
// much more room in memory than in the file, and 8 MB could hold
// millions of short ones. The game's own are long: a packed log is full
// at some 290 000 (internal/files/packed.go), a plain one at 50 000.
const maxLogLines = 400_000

// anyTooLong tells whether any log among the files is.
func anyTooLong(files map[string]string) bool {
	for name, content := range files {
		if strings.HasSuffix(name, logEnd) && tooLong(content) {
			return true
		}
	}
	return false
}

// tooLong tells whether a log has more lines than are merged. A damaged
// piece is a line as well, so why it can't be read is of no matter.
func tooLong(content string) bool {
	n := 0
	for range saved.LogLines(content) { //nolint:errcheck // as above
		if n++; n > maxLogLines {
			return true
		}
	}
	return false
}

// readLog reads a log's lines. Empty lines are left out.
func readLog(content string) []logLine {
	var lines []logLine
	var last time.Time
	var damaged saved.Damaged
	defer damaged.Log()
	for text, err := range saved.LogLines(content) {
		if err != nil {
			damaged.Add(text, err)
		}
		if strings.TrimSpace(text) == "" {
			continue
		}
		var r struct {
			Time   time.Time `json:"time"`
			Shape  *int      `json:"shape"`
			Chosen *int      `json:"chosen"`
			Result string    `json:"result"`
			answerKnown
		}
		line := logLine{text: text, at: last}
		if json.Unmarshal([]byte(text), &r) == nil && !r.Time.IsZero() {
			// Go reads an offset that is the server's own as the
			// server's zone, summer time and all: only the offset
			_, offset := r.Time.Zone()
			r.Time = r.Time.In(time.FixedZone("", offset))
			line.readable, line.at = true, r.Time
			line.day = r.Time.Format(time.DateOnly)
			line.right = r.Shape != nil && r.Chosen != nil &&
				*r.Shape == *r.Chosen
			line.star = r.Result == "stjerne"
			if line.right {
				line.points = r.leastPoints()
			} else if !r.Time.Before(sinceStarPoints) {
				line.points = toneLeast[r.Result]
			}
			last = r.Time
		}
		lines = append(lines, line)
	}
	return lines
}

// answerKnown is what a line says of how an answer was given. A line with
// something else than a number there is an answer all the same.
type answerKnown struct {
	Millis  any    `json:"millis"`
	Replays any    `json:"replays"`
	Source  string `json:"source"`
}

// leastPoints is what a right answer is sure to have given. The points of
// a Vekeprøve come at its end, and one that is left gives none: they are
// counted by the test itself (proved).
func (a answerKnown) leastPoints() int {
	millis, _ := a.Millis.(float64)
	replays, _ := a.Replays.(float64)
	switch {
	case a.Source == "weeklyTest":
		return 0
	case millis <= 0 || replays > 0:
		// no time told, or it may be counted from another playing
		return pointsPerRight
	}
	const long = 60_000 // it gives no other points than this
	return praise.LeastPoints(int(min(millis, long)),
		a.Source == "leksjon")
}

// toneLeast is what the hidden tone gives at least, with no combo. What it
// gave before sinceStarPoints nobody has written down.
var (
	toneLeast = map[string]int{
		"stjerne": praise.StarPoints, "sein": praise.SlowPoints}
	sinceStarPoints = time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
)

// joinLogs is every line of a and b, once, the oldest first. The order
// matters to the game: a medal is won by the last answers to a shape
// (internal/game/medals.go), so the two devices' answers must lie in
// the order they were given, not one device's after the other's.
//
// Lines of the same time are ordered by their text, so that a joined
// with b is the very same file as b joined with a. An unreadable line
// comes after the readable ones of its time: below the line it was
// found under.
func joinLogs(a, b []logLine) []logLine {
	place := make(map[string]int, len(a)+len(b))
	joined := make([]logLine, 0, len(a)+len(b))
	for _, line := range slices.Concat(a, b) {
		i, seen := place[line.text]
		if !seen {
			place[line.text] = len(joined)
			joined = append(joined, line)
		} else if line.at.Before(joined[i].at) {
			// only an unreadable line can have two times: the first
			joined[i].at = line.at
		}
	}
	slices.SortFunc(joined, func(x, y logLine) int {
		if c := x.at.Compare(y.at); c != 0 {
			return c
		}
		if x.readable != y.readable {
			if x.readable {
				return -1
			}
			return 1
		}
		return cmp.Compare(x.text, y.text)
	})
	return joined
}

// joinLogFiles is joinLogs for two logs as files.
func joinLogFiles(a, b string) string {
	return writeLog(joinLogs(readLog(a), readLog(b)),
		saved.HasPacked(a) || saved.HasPacked(b))
}

// linesAfter is the lines of answers given after t: what a reset of the
// progress at t leaves of a log. The zero t leaves them all. A damaged
// packed piece is left too: it may hold answers from after t.
func linesAfter(lines []logLine, t time.Time) []logLine {
	if t.IsZero() {
		return lines
	}
	var after []logLine
	for _, line := range lines {
		if line.at.After(t) || saved.IsPacked(line.text) {
			after = append(after, line)
		}
	}
	return after
}

// writeLog is the log as a file again, every line ended, or packed.
func writeLog(lines []logLine, packed bool) string {
	if packed {
		return saved.PackLines(func(yield func(string) bool) {
			for _, line := range lines {
				if !yield(line.text) {
					return
				}
			}
		})
	}
	var b strings.Builder
	for _, line := range lines {
		b.WriteString(line.text)
		b.WriteByte('\n')
	}
	return b.String()
}
