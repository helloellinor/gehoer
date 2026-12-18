package drill

import (
	"testing"
	"time"
)

func TestWeeklyTestDue(t *testing.T) {
	p := &Progress{}
	at := func(s string) time.Time {
		d, _ := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
		return d
	}
	if !p.WeeklyTestDue(at("2026-12-18 09:00"), 7) {
		t.Fatal("never taken: not due")
	}
	p.WeeklyTests = []WeeklyTest{{Day: "2026-12-18", Right: 5, Total: 7}}
	for _, c := range []struct {
		now string
		due bool
	}{
		{"2026-12-18 23:59", false},
		{"2026-12-24 23:59", false}, // six days
		{"2026-12-25 00:01", true},  // a week
		{"2027-01-30 12:00", true},
	} {
		if got := p.WeeklyTestDue(at(c.now), 7); got != c.due {
			t.Errorf("%s: due %v, want %v", c.now, got, c.due)
		}
	}
	if l, ok := p.LastWeeklyTest(); !ok || l.Right != 5 {
		t.Errorf("last = %v, %v", l, ok)
	}
}
