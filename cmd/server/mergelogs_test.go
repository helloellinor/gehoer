package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	saved "gehoer/internal/files"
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
	return joinLogFiles(a, b)
}

// packedLog is a log as a browser that packs keeps it.
func packedLog(t *testing.T, lines []string) string {
	t.Helper()
	log := saved.PackLines(slices.Values(lines))
	if !saved.HasPacked(log) {
		t.Fatal("too few lines to pack")
	}
	return log
}

// manyAnswers is n answers, ten minutes apart, enough to be packed.
func manyAnswers(from time.Time, n int) []string {
	lines := make([]string, n)
	for i := range lines {
		at := from.Add(time.Duration(i) * 10 * time.Minute)
		lines[i] = answerLine(at.Add(time.Duration(i)), i%12, i%11)
	}
	return lines
}

// Two devices, both packing, or one with a page from before: every answer
// once, the same in either order, and merging again changes nothing.
func TestMergePacked(t *testing.T) {
	shared := manyAnswers(morning, 1500)
	// some of the phone's are from between the shared ones
	phone := slices.Concat(shared[:700],
		manyAnswers(morning.Add(time.Minute), 900), shared[700:])
	laptop := slices.Concat(shared,
		manyAnswers(morning.AddDate(0, 1, 0), 600))
	for _, c := range []struct{ name, a, b string }{
		{"both pack", packedLog(t, phone), packedLog(t, laptop)},
		{"one does", packedLog(t, phone), file(laptop...)},
		{"an old page has added", packedLog(t, shared) +
			file(phone...), packedLog(t, laptop)},
	} {
		with := func(log string) []byte {
			files := wholeFiles()
			files[answersKey] = log
			return doc(t, "", files)
		}
		a, b := with(c.a), with(c.b)
		got := merge(t, a, b, nil)
		same(t, 0, c.name+", b with a", merge(t, b, a, nil), got)
		same(t, 0, c.name+", a again", merge(t, got, a, nil), got)
		same(t, 0, c.name+", b again", merge(t, got, b, nil), got)

		log := filesOf(t, got)[answersKey]
		if len(log) > len(c.a)+len(file(laptop...))/2 {
			t.Errorf("%s: %d characters, not packed",
				c.name, len(log))
		}
		// the same as without any packing
		plain := merge(t, with(file(phone...)),
			with(file(laptop...)), nil)
		want := filesOf(t, plain)
		if joined := writeLog(readLog(log), false); joined !=
			want[answersKey] {
			t.Errorf("%s: %d lines, want %d", c.name,
				strings.Count(joined, "\n"),
				strings.Count(want[answersKey], "\n"))
		}
		if p := filesOf(t, got)[progressKey]; p != want[progressKey] {
			t.Errorf("%s: %s\nwant %s", c.name, p,
				want[progressKey])
		}
	}
}

// A damaged packed piece is kept as it is, also through a reset, and
// what the other device has of its answers is there.
func TestMergeDamagedPiece(t *testing.T) {
	lines := manyAnswers(morning, 1500)
	whole := packedLog(t, lines)
	first, rest, _ := strings.Cut(whole, "\n")
	broken := first[:len(first)/2]
	damaged := broken + "\n" + rest

	got := readLog(joined(damaged, whole))
	if n := len(got); n != len(lines)+1 {
		t.Errorf("%d lines, want %d and the piece", n, len(lines))
	}
	if again := joined(joined(damaged, whole), damaged); again !=
		joined(whole, damaged) {
		t.Error("merged again it is another log")
	}
	after := linesAfter(got, morning.AddDate(1, 0, 0))
	if len(after) != 1 || after[0].text != broken {
		t.Errorf("after a reset: %d lines, want the piece", len(after))
	}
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
	got := writeLog(linesAfter(lines, at), false)
	if got != file(then) {
		t.Errorf("after a reset: %q, want only %q", got, then)
	}
	if got := linesAfter(lines, time.Time{}); len(got) != 3 {
		t.Errorf("without a reset: %d lines, want all 3", len(got))
	}
}
