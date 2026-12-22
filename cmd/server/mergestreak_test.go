package main

import "testing"

// 14 December 2026 is a Monday.
const (
	mon, tue, wed = "2026-12-14", "2026-12-15", "2026-12-16"
	thu, fri, sat = "2026-12-17", "2026-12-18", "2026-12-19"
	sun, nextMon  = "2026-12-20", "2026-12-21"
)

func TestMergeStreaks(t *testing.T) {
	for _, c := range []struct {
		name    string
		a, b    streak
		played  []string
		goalDay string
		want    streak
	}{
		{"the example at the top of mergestreak.go",
			streak{days: 5, last: fri}, streak{days: 1, last: sat},
			nil, sat, streak{days: 6, last: sat}},
		{"the same streak on both",
			streak{days: 5, last: fri}, streak{days: 5, last: fri},
			nil, fri, streak{days: 5, last: fri}},
		{"none on either", streak{}, streak{}, nil, "", streak{}},
		{"one device is new",
			streak{days: 5, last: fri}, streak{},
			nil, fri, streak{days: 5, last: fri}},
		{"every other day: the log has what the runs forgot",
			streak{1, fri, 1, wed}, streak{1, thu, 1, tue},
			[]string{mon, tue, wed, thu, fri},
			fri, streak{days: 5, last: fri}},
		{"a long streak that ended does not beat the one going on",
			streak{days: 40, last: "2026-06-01"},
			streak{days: 2, last: fri}, nil, fri,
			streak{2, fri, 40, "2026-06-01"}},
		{"opened yesterday's day after: not broken yet",
			streak{days: 5, last: fri}, streak{days: 4, last: thu},
			nil, sat, streak{days: 5, last: fri}},
		{"lowered to 0 when the player came back: it stays so",
			streak{0, fri, 5, fri}, streak{days: 5, last: fri},
			nil, sun, streak{0, fri, 5, fri}},
		{"broken, and begun again",
			streak{1, sun, 5, fri}, streak{days: 5, last: fri},
			nil, sun, streak{1, sun, 5, fri}},
		{"repaired on one: the other does not break it again",
			streak{days: 8, last: nextMon}, streak{0, fri, 5, fri},
			nil, nextMon, streak{days: 8, last: nextMon}},
		{"the other device played the missed day",
			streak{1, sun, 5, fri}, streak{days: 1, last: sat},
			nil, sun, streak{days: 7, last: sun}},
		{"a day that can't be read counts for nothing",
			streak{days: 3, last: "x"}, streak{days: 1, last: fri},
			nil, fri, streak{days: 1, last: fri}},
	} {
		t.Run(c.name, func(t *testing.T) {
			merge := func(a, b streak) streak {
				return mergeStreaks([]streak{a, b},
					c.played, c.goalDay)
			}
			got := merge(c.a, c.b)
			if got != c.want {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
			if other := merge(c.b, c.a); other != got {
				t.Errorf("b with a: %+v, want %+v", other, got)
			}
			if again := merge(got, c.b); again != got {
				t.Errorf("again: %+v, want %+v", again, got)
			}
		})
	}
}
