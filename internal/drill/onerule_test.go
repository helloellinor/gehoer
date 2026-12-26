package drill

import (
	"testing"
	"time"
)

// A line of the log is an answer to all that read it, or to none: the
// medals, the streak and the statistics count the same ones.
func TestOneRuleForTheLog(t *testing.T) {
	BuildShapes()
	now := local(2026, 12, 23, 12, 0)
	fixClock(t, now)
	const root = 30
	in := func(k Kind, shape, chosen int, st Style, root int) string {
		return answer(t, now, k, shape, chosen, st, root)
	}
	for _, c := range []struct {
		name string
		line string
		want int
	}{
		{"right", in(KindInterval, Perf5, Perf5, StyleUp, root), 1},
		{"wrong", in(KindInterval, Perf5, Perf4, StyleUp, root), 1},
		{"no such kind", in(KindRhythm, 0, 0, StyleUp, root), 0},
		{"no such shape", in(KindInterval, 99, 0, StyleUp, root), 0},
		{"chose nothing", in(KindInterval, 0, -1, StyleUp, root), 1},
		{"chose less than nothing",
			in(KindInterval, 0, -2, StyleUp, root), 0},
		{"chose what is not there",
			in(KindInterval, 0, 99, StyleUp, root), 0},
		{"no such style", in(KindInterval, 0, 0, StyleCount, root), 0},
		{"no such root", in(KindInterval, 0, 0, StyleUp, -1), 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			store := logged(t, []string{c.line})
			if n := len(store.Answers()); n != c.want {
				t.Errorf("Answers gives %d, want %d", n, c.want)
			}
			if n := store.Statistics().Answers; n != c.want {
				t.Errorf("the statistics count %d, want %d", n,
					c.want)
			}
		})
	}
}

// Days are counted alike forward and back: tomorrow is one day ahead, not
// today.
func TestDaysBetween(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"2026-12-23", "2026-12-23", 0},
		{"2026-12-23", "2026-12-24", 1},
		{"2026-12-24", "2026-12-23", -1},
		{"2026-12-30", "2026-12-23", -7},
		{"2026-12-31", "2027-01-01", 1},
		{"2026-03-28", "2026-03-30", 2}, // summer time begins
		{"2028-02-28", "2028-03-01", 2}, // a leap year
		{"", "2026-12-23", 0},
		{"2026-12-23", "i dag", 0},
	} {
		if n := daysBetween(c.a, c.b); n != c.want {
			t.Errorf("from %q to %q: %d days, want %d", c.a, c.b,
				n, c.want)
		}
	}
}

// The Vekeprøve is due when its date cannot be read, and not when it is
// dated ahead of the clock.
func TestWeeklyTestOddDates(t *testing.T) {
	now := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		day string
		due bool
	}{
		{"2026-12-16", true},
		{"2026-12-17", false},
		{"2027-02-01", false},
		{"", true},
		{"i går", true},
	} {
		p := &Progress{WeeklyTests: []WeeklyTest{{Day: c.day}}}
		if got := p.WeeklyTestDue(now, 7); got != c.due {
			t.Errorf("taken %q: due %v, want %v", c.day, got, c.due)
		}
	}
}
