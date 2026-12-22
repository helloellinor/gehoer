package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Every log and card here is made up.

// answerLine is an answer as the game writes it to svar.jsonl.
func answerLine(at time.Time, shape, chosen int) string {
	return fmt.Sprintf(`{"time":%q,"kind":0,"shape":%d,"chosen":%d,`+
		`"style":1,"root":28,"millis":2310,"replays":0,`+
		`"source":"leksjon","device":"telefon","midi":[60,67]}`,
		at.Format(time.RFC3339Nano), shape, chosen)
}

// file is lines as a file, each ended.
func file(lines ...string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// joined is two log files joined, as a file.
func joined(a, b string) string {
	return writeLog(joinLogs(readLog(a), readLog(b)))
}

func TestJoinLogs(t *testing.T) {
	start := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	var l [6]string
	for i := range l {
		at := start.Add(time.Duration(i) * time.Minute)
		l[i] = answerLine(at, i, i)
	}
	// the same moment as l[3], written in another zone: another line
	oslo := time.FixedZone("", 3600)
	zoned := answerLine(start.Add(3*time.Minute).In(oslo), 9, 9)
	const cut = `{"time":"2026-12-14T09:0`

	for _, c := range []struct{ name, a, b, want string }{
		{"the example at the top of mergelogs.go",
			file(l[1], l[2], l[3], l[5]), file(l[1], l[2], l[4]),
			file(l[1], l[2], l[3], l[4], l[5])},
		{"the same log", file(l[0], l[1]), file(l[0], l[1]),
			file(l[0], l[1])},
		{"one is empty", "", file(l[0]), file(l[0])},
		{"both are empty", "", "", ""},
		{"the last line has no end", l[0], file(l[0], l[1]),
			file(l[0], l[1])},
		{"times are compared, not their text", file(zoned),
			file(l[2], l[4]), file(l[2], zoned, l[4])},
		{"two answers of the same moment",
			file(answerLine(start, 5, 5)), file(l[0]),
			file(l[0], answerLine(start, 5, 5))},
		{"a line cut short stays below the one above it",
			file(l[0], cut, l[3]), file(l[0], l[1]),
			file(l[0], cut, l[1], l[3])},
		{"a line cut short is kept, first in a log",
			file(cut), file(l[0]), file(cut, l[0])},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := joined(c.a, c.b)
			if got != c.want {
				t.Errorf("got\n%swant\n%s", got, c.want)
			}
			if other := joined(c.b, c.a); other != got {
				t.Errorf("b with a\n%swant\n%s", other, got)
			}
			if again := joined(got, c.b); again != got {
				t.Errorf("again\n%swant\n%s", again, got)
			}
		})
	}
}

// What a line says: whether it was right, a star, and its day, which is
// the one the player's own clock wrote.
func TestReadLog(t *testing.T) {
	// half past midnight, and still the 18th in UTC
	half := time.Date(2026, 12, 19, 0, 30, 0, 0,
		time.FixedZone("", 3600))
	const star = `{"time":"2026-12-18T23:30:00Z","shape":7,` +
		`"result":"stjerne"}`
	lines := readLog(file(
		answerLine(half, 7, 7), answerLine(half, 7, 5),
		star, strings.Replace(star, "stjerne", "sein", 1),
		`{"shape":7,"chosen":7}`))
	type said struct {
		day                   string
		right, star, readable bool
	}
	want := []said{
		{"2026-12-19", true, false, true},
		{"2026-12-19", false, false, true},
		{"2026-12-18", false, true, true},
		{"2026-12-18", false, false, true},
		{"", false, false, false}, // no time: counts for nothing
	}
	if len(lines) != len(want) {
		t.Fatalf("%d lines, want %d", len(lines), len(want))
	}
	for i, l := range lines {
		got := said{l.day, l.right, l.star, l.readable}
		if got != want[i] {
			t.Errorf("line %d: %+v, want %+v", i, got, want[i])
		}
	}
}

func TestLinesAfter(t *testing.T) {
	at := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	before, then := answerLine(at, 1, 1), answerLine(at.Add(1), 2, 2)
	lines := readLog(file(before, "cut", then))
	if got := writeLog(linesAfter(lines, at)); got != file(then) {
		t.Errorf("after a reset: %q, want only %q", got, then)
	}
	if got := linesAfter(lines, time.Time{}); len(got) != 3 {
		t.Errorf("without a reset: %d lines, want all 3", len(got))
	}
}
