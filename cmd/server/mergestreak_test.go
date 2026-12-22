package main

import (
	"testing"
	"time"
)

// 14 December 2026 is a Monday.
const (
	mon, tue, wed = "2026-12-14", "2026-12-15", "2026-12-16"
	thu, fri, sat = "2026-12-17", "2026-12-18", "2026-12-19"
	sun, nextMon  = "2026-12-20", "2026-12-21"
)

func TestMergeStreaks(t *testing.T) {
	for _, c := range []struct {
		name   string
		a, b   streak
		played []string
		want   streak
	}{
		{"the example at the top of mergestreak.go",
			streak{days: 5, last: fri}, streak{days: 1, last: sat},
			nil, streak{days: 6, last: sat}},
		{"the same streak on both",
			streak{days: 5, last: fri}, streak{days: 5, last: fri},
			nil, streak{days: 5, last: fri}},
		{"none on either", streak{}, streak{}, nil, streak{}},
		{"one device is new",
			streak{days: 5, last: fri}, streak{},
			nil, streak{days: 5, last: fri}},
		{"every other day: the log has what the runs forgot",
			streak{1, fri, 1, wed}, streak{1, thu, 1, tue},
			[]string{mon, tue, wed, thu, fri},
			streak{days: 5, last: fri}},
		{"a long streak that ended does not beat the one going on",
			streak{days: 40, last: "2026-06-01"},
			streak{days: 2, last: fri}, nil,
			streak{2, fri, 40, "2026-06-01"}},
		{"one is a day behind",
			streak{days: 5, last: fri}, streak{days: 4, last: thu},
			nil, streak{days: 5, last: fri}},
		{"broken on one: left for the game to judge again",
			streak{0, fri, 5, fri}, streak{days: 5, last: fri},
			nil, streak{days: 5, last: fri}},
		{"broken, and begun again",
			streak{1, sun, 5, fri}, streak{days: 5, last: fri},
			nil, streak{1, sun, 5, fri}},
		{"repaired on one: the other does not break it again",
			streak{days: 8, last: nextMon}, streak{0, fri, 5, fri},
			nil, streak{days: 8, last: nextMon}},
		{"the other device played the missed day",
			streak{1, sun, 5, fri}, streak{days: 1, last: sat},
			nil, streak{days: 7, last: sun}},
		{"a day that can't be read counts for nothing",
			streak{days: 3, last: "x"}, streak{days: 1, last: fri},
			nil, streak{days: 1, last: fri}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var log []string
			for _, day := range c.played {
				at, err := time.Parse(time.DateOnly, day)
				if err != nil {
					t.Fatal(err)
				}
				noon := at.Add(12 * time.Hour)
				log = append(log, answerLine(noon, 1, 1))
			}
			answers := readLog(file(log...))
			merge := func(a, b streak) streak {
				return mergeStreaks([]streak{a, b}, answers)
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
