package drill

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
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
	c := &CardStore{LogPath: filepath.Join(dir, "svar.jsonl"),
		bonusPath: filepath.Join(dir, "bonus.jsonl")}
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
		since   time.Time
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
			in(KindInterval, 0, -1),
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
			months: map[int]int{5: 3},
			since:  local(2026, 12, 17, 23, 59)},
		{name: "fourteen days back, not fifteen", now: now,
			lines: []string{
				right(local(2026, 12, 4, 23, 59)),
				right(local(2026, 12, 5, 0, 0)),
			}, answers: 2, charted: 2,
			days:   map[int]int{0: 1},
			months: map[int]int{5: 2},
			since:  local(2026, 12, 4, 23, 59)},
		// on no day's bar, but in this month's
		{name: "a time ahead of the clock", now: now,
			lines:   []string{right(local(2026, 12, 19, 8, 0))},
			answers: 1, charted: 1,
			months: map[int]int{5: 1},
			since:  local(2026, 12, 19, 8, 0)},
		{name: "six months back, not seven", now: now,
			lines: []string{
				right(local(2026, 6, 30, 23, 59)),
				right(local(2026, 7, 1, 0, 0)),
				right(local(2026, 12, 1, 0, 0)),
			}, answers: 3, charted: 3,
			months: map[int]int{0: 1, 5: 1},
			since:  local(2026, 6, 30, 23, 59)},
		{name: "over new year", now: newYear, lines: []string{
			right(local(2026, 12, 31, 22, 0)),
			right(local(2026, 8, 1, 0, 0)),
		}, answers: 2, charted: 2,
			days:   map[int]int{11: 1},
			months: map[int]int{0: 1, 4: 1},
			since:  local(2026, 12, 31, 22, 0)},
		{name: "only the twelve intervals in the charts", now: now,
			lines: []string{
				in(KindChord, chordMajor, chordMinor),
				in(KindInterval, aug2, aug2),
				in(KindInterval, Maj3, Min3),
			}, answers: 3, wrong: 2, charted: 1,
			days:   map[int]int{13: 3},
			months: map[int]int{5: 3},
			since:  now},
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
			if !st.since.Equal(tt.since) {
				t.Errorf("since = %v, want %v", st.since,
					tt.since)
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

// Statistics names the mix-ups, the commonest first, split by style
// and by root, and fills the interval charts.
func TestStatisticsConfusions(t *testing.T) {
	BuildShapes()
	now := local(2026, 12, 18, 9, 0)
	fixClock(t, now)
	a := func(k Kind, shape, chosen int, st Style, root int) string {
		return answer(t, now, k, shape, chosen, st, root)
	}
	st := logged(t, []string{
		// stor sekst taken for stor ters three times, from C, D, C
		a(KindInterval, Maj6, Maj3, StyleUp, 28),
		a(KindInterval, Maj6, Maj3, StyleDown, 29),
		a(KindInterval, Maj6, Maj3, StyleUp, 35),
		a(KindInterval, Maj6, Maj6, StyleUp, 28),
		// a chord mix-up as common as the interval ones: those go
		// first, by kind, then by the shape asked
		a(KindChord, chordMajor, chordMinor, StyleTogether, 30),
		a(KindInterval, Maj2, Min2, StyleUp, 28),
		a(KindInterval, Min2, Maj2, StyleTogether, 31),
		a(KindInterval, Perf5, Perf5, StyleUp, 28),
	}).Statistics()

	if st.Answers != 8 || st.Wrong != 6 {
		t.Fatalf("answers %d, wrong %d; want 8, 6", st.Answers,
			st.Wrong)
	}
	type mix struct {
		kind          Kind
		asked, chosen int
		count, total  int
	}
	var got []mix
	for _, cf := range st.Confusions {
		got = append(got, mix{cf.kind, cf.Asked, cf.Chosen,
			cf.Count, cf.AskedTotal})
	}
	want := []mix{
		{KindInterval, Maj6, Maj3, 3, 4},
		{KindInterval, Min2, Maj2, 1, 1},
		{KindInterval, Maj2, Min2, 1, 1},
		{KindChord, chordMajor, chordMinor, 1, 1},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Confusions =\n%v\nwant\n%v", got, want)
	}
	top := st.Confusions[0]
	if top.ByStyle != [3]int{2, 1, 0} {
		t.Errorf("ByStyle = %v, want [2 1 0]", top.ByStyle)
	}
	// root 28 is C, 29 D, 35 the C an octave up
	if top.ByRoot != [7]int{2, 1, 0, 0, 0, 0, 0} {
		t.Errorf("ByRoot = %v, want [2 1 0 0 0 0 0]", top.ByRoot)
	}
	if st.Asked[Maj6] != 4 || st.Got[Maj6] != 1 ||
		st.Mixed[Maj6][Maj3] != 3 {
		t.Errorf("stor sekst: asked %d, got %d, as ters %d; "+
			"want 4, 1, 3", st.Asked[Maj6], st.Got[Maj6],
			st.Mixed[Maj6][Maj3])
	}
	if st.Asked[Perf5] != 1 || st.Got[Perf5] != 1 {
		t.Errorf("kvint: asked %d, got %d; want 1, 1",
			st.Asked[Perf5], st.Got[Perf5])
	}
}

// The bonus rounds are counted with the answers: a skipped round
// counts, but says nothing about the names.
func TestStatisticsBonus(t *testing.T) {
	BuildShapes()
	c := logged(t, nil)
	var lines []string
	for _, r := range []BonusRecord{
		{Shape: Perf5, Tone: "G", Typed: "G", Result: "stjerne"},
		{Shape: Perf5, Tone: "G", Typed: "G", Result: "sein"},
		{Shape: Maj3, Tone: "E", Typed: "Es", Result: "feil"},
		{Shape: Maj3, Tone: "E", Typed: "Es", Result: "feil"},
		{Shape: Maj3, Tone: "E", Result: "hoppa"},
		{Shape: 99, Tone: "X", Result: "feil"}, // no such interval
	} {
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, string(b))
	}
	writeLines(t, c.bonusPath, append(lines, "{"))

	b := c.Statistics().bonus
	if b.Rounds != 5 || b.Stars != 1 || b.Slow != 1 ||
		b.Wrong != 2 || b.Skipped != 1 {
		t.Fatalf("rounds %d: %d stars, %d slow, %d wrong, %d "+
			"skipped; want 5: 1, 1, 2, 1", b.Rounds, b.Stars,
			b.Slow, b.Wrong, b.Skipped)
	}
	// the most mistakes first
	tones := b.ByTone
	if len(tones) != 2 || tones[0].Name != "E" ||
		tones[0].Right != 0 || tones[0].Total != 2 ||
		tones[0].Typed["Es"] != 2 || tones[1].Name != "G" ||
		tones[1].Right != 2 || tones[1].Total != 2 {
		t.Fatalf("ByTone = %+v", tones)
	}
	third := Shapes[KindInterval][Maj3].Name
	if len(b.ByInterval) != 2 || b.ByInterval[0].Name != third {
		t.Fatalf("ByInterval = %+v", b.ByInterval)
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
	writeLines(t, c.bonusPath, []string{`{"result":"stjerne"}`,
		rubbish, `{"result":"stjerne"}`})
	if n := len(c.Answers()); n != 3 {
		t.Errorf("Answers gives %d, want 3", n)
	}
	st := c.Statistics()
	if st.Answers != 3 {
		t.Errorf("the statistics count %d, want 3", st.Answers)
	}
	if st.bonus.Rounds != 2 {
		t.Errorf("%d bonus rounds, want 2", st.bonus.Rounds)
	}
}
