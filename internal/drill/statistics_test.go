package drill

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// answer is one line of the answer log, as the game writes it.
func answer(t *testing.T, at time.Time, k Kind, shape, chosen int,
	st Style, root int) string {
	t.Helper()
	b, err := json.Marshal(AnswerRecord{Time: at, Kind: int(k),
		Shape: shape, Chosen: chosen, Style: int(st), Root: root})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// writeLines writes lines to path, one to a line.
func writeLines(t *testing.T, path string, lines []string) {
	t.Helper()
	data := []byte(strings.Join(lines, "\n"))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// logged makes a store whose answer log holds lines; nil lines: no
// log at all.
func logged(t *testing.T, lines []string) *CardStore {
	t.Helper()
	dir := t.TempDir()
	c := &CardStore{LogPath: filepath.Join(dir, "svar.jsonl")}
	if lines != nil {
		writeLines(t, c.LogPath, lines)
	}
	return c
}

// fixClock sets the game's clock to now until the test ends.
func fixClock(t *testing.T, now time.Time) {
	Now = func() time.Time { return now }
	t.Cleanup(func() { Now = time.Now })
}

// local is a time on the local clock, as the game's clock gives it.
func local(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, time.Local)
}

// Statistics counts the answers in the log by day and by month, the
// day and the month by the calendar, and skips lines it cannot use.
func TestStatisticsCounts(t *testing.T) {
	BuildShapes()
	now := local(2026, 12, 18, 9, 0)
	newYear := local(2027, 1, 2, 9, 0)
	right := func(at time.Time) string {
		return answer(t, at, KindInterval, Perf5, Perf5, StyleUp, 28)
	}
	in := func(k Kind, shape, chosen int) string {
		return answer(t, now, k, shape, chosen, StyleUp, 28)
	}
	tests := []struct {
		name    string
		now     time.Time
		lines   []string // nil: no log file
		answers int
		wrong   int
		days    map[int]int // index: count; the rest 0
		months  map[int]int
		charted int // intervals counted in Asked
	}{
		{name: "no log", now: now},
		{name: "empty log", now: now, lines: []string{}},
		{name: "unreadable lines", now: now, lines: []string{
			"", "{", "nonsens", `{"time": 7}`,
		}},
		{name: "records out of range", now: now, lines: []string{
			in(-1, 0, 0),
			in(KindRhythm, 0, 0),
			in(KindInterval, -1, 0),
			in(KindInterval, 99, 0),
			in(KindInterval, 0, 99),
			in(KindInterval, 0, -2),
			answer(t, now, KindInterval, 0, 0, StyleCount, 28),
			answer(t, now, KindInterval, 0, 0, -1, 28),
			answer(t, now, KindInterval, 0, 0, StyleUp, -1),
		}},
		{name: "today and the day before", now: now,
			lines: []string{
				right(local(2026, 12, 17, 23, 59)),
				right(local(2026, 12, 18, 0, 0)),
				right(now),
			}, answers: 3, charted: 3,
			days:   map[int]int{12: 1, 13: 2},
			months: map[int]int{5: 3}},
		{name: "fourteen days back, not fifteen", now: now,
			lines: []string{
				right(local(2026, 12, 4, 23, 59)),
				right(local(2026, 12, 5, 0, 0)),
			}, answers: 2, charted: 2,
			days:   map[int]int{0: 1},
			months: map[int]int{5: 2}},
		// on no day's bar, but in this month's
		{name: "a time ahead of the clock", now: now,
			lines:   []string{right(local(2026, 12, 19, 8, 0))},
			answers: 1, charted: 1,
			months: map[int]int{5: 1}},
		{name: "six months back, not seven", now: now,
			lines: []string{
				right(local(2026, 6, 30, 23, 59)),
				right(local(2026, 7, 1, 0, 0)),
				right(local(2026, 12, 1, 0, 0)),
			}, answers: 3, charted: 3,
			months: map[int]int{0: 1, 5: 1}},
		{name: "over new year", now: newYear, lines: []string{
			right(local(2026, 12, 31, 22, 0)),
			right(local(2026, 8, 1, 0, 0)),
		}, answers: 2, charted: 2,
			days:   map[int]int{11: 1},
			months: map[int]int{0: 1, 4: 1}},
		{name: "only the twelve intervals in the charts", now: now,
			lines: []string{
				in(KindChord, chordMajor, chordMinor),
				in(KindInterval, aug2, aug2),
				in(KindInterval, Maj3, Min3),
			}, answers: 3, wrong: 2, charted: 1,
			days:   map[int]int{13: 3},
			months: map[int]int{5: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixClock(t, tt.now)
			st := logged(t, tt.lines).Statistics()
			if st.Answers != tt.answers || st.Wrong != tt.wrong {
				t.Fatalf("answers %d, wrong %d; want %d, %d",
					st.Answers, st.Wrong, tt.answers,
					tt.wrong)
			}
			var days [14]int
			for i, n := range tt.days {
				days[i] = n
			}
			if st.Days != days {
				t.Errorf("Days = %v, want %v", st.Days, days)
			}
			var months [6]int
			for i, n := range tt.months {
				months[i] = n
			}
			if st.Months != months {
				t.Errorf("Months = %v, want %v", st.Months,
					months)
			}
			charted := 0
			for _, n := range st.Asked {
				charted += n
			}
			if charted != tt.charted {
				t.Errorf("intervals charted %d, want %d",
					charted, tt.charted)
			}
		})
	}
}

// Statistics fills the interval charts: how often each was asked, got
// right, and taken for which other.
func TestStatisticsCharts(t *testing.T) {
	BuildShapes()
	now := local(2026, 12, 18, 9, 0)
	fixClock(t, now)
	a := func(k Kind, shape, chosen int, st Style, root int) string {
		return answer(t, now, k, shape, chosen, st, root)
	}
	st := logged(t, []string{
		// stor sekst taken for stor ters three times
		a(KindInterval, Maj6, Maj3, StyleUp, 28),
		a(KindInterval, Maj6, Maj3, StyleDown, 29),
		a(KindInterval, Maj6, Maj3, StyleUp, 35),
		a(KindInterval, Maj6, Maj6, StyleUp, 28),
		a(KindChord, chordMajor, chordMinor, StyleTogether, 30),
		a(KindInterval, Maj2, Min2, StyleUp, 28),
		a(KindInterval, Min2, Maj2, StyleTogether, 31),
		a(KindInterval, Perf5, Perf5, StyleUp, 28),
		// a kvint whose time ran out: wrong, and taken for nothing
		a(KindInterval, Perf5, -1, StyleUp, 28),
	}).Statistics()

	if st.Answers != 9 || st.Wrong != 7 {
		t.Fatalf("answers %d, wrong %d; want 9, 7", st.Answers,
			st.Wrong)
	}
	if st.Mixed[Min2][Maj2] != 1 || st.Mixed[Maj2][Min2] != 1 {
		t.Errorf("the seconds: %d and %d mixed up, want 1, 1",
			st.Mixed[Min2][Maj2], st.Mixed[Maj2][Min2])
	}
	if st.Asked[Maj6] != 4 || st.Got[Maj6] != 1 ||
		st.Mixed[Maj6][Maj3] != 3 {
		t.Errorf("stor sekst: asked %d, got %d, as ters %d; "+
			"want 4, 1, 3", st.Asked[Maj6], st.Got[Maj6],
			st.Mixed[Maj6][Maj3])
	}
	if st.Asked[Perf5] != 2 || st.Got[Perf5] != 1 ||
		st.Mixed[Perf5] != [12]int{} {
		t.Errorf("kvint: asked %d, got %d, taken for %v; want 2, 1 "+
			"and nothing", st.Asked[Perf5], st.Got[Perf5],
			st.Mixed[Perf5])
	}
}

// A line of rubbish costs only itself, however long it is: a disk that
// failed in the middle of a write can leave one. The answers after it
// are read.
func TestLongLineInLog(t *testing.T) {
	BuildShapes()
	fixClock(t, local(2026, 12, 23, 12, 0))
	right := answer(t, Now(), KindInterval, Perf5, Perf5, 0, 30)
	rubbish := strings.Repeat("x", 100_000)
	c := logged(t, []string{right, rubbish, right, right})
	if n := len(c.Answers()); n != 3 {
		t.Errorf("Answers gives %d, want 3", n)
	}
	st := c.Statistics()
	if st.Answers != 3 {
		t.Errorf("the statistics count %d, want 3", st.Answers)
	}
}
