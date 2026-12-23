package main

// The few ways of counting that every section uses.

import (
	"sort"
	"time"
)

// share is how many were right of how many.
type share struct{ Right, All int }

func (s *share) add(right bool) {
	s.All++
	if right {
		s.Right++
	}
}

// Percent is the part that was right, rounded to the nearest whole one;
// 0 when there is nothing to count. It says nothing of how sure it is:
// one right of one is 100, as is fifty of fifty, so the page shows All
// beside it.
func (s share) Percent() int {
	if s.All == 0 {
		return 0
	}
	return (s.Right*100 + s.All/2) / s.All
}

// row is one line in a small table. Where only a number is counted, and
// nothing is right or wrong, it is in Share.All.
type row struct {
	Name  string
	Share share
}

// shares are counted under names: a register, a device, a date.
type shares map[string]*share

func (s shares) add(name string, right bool) {
	if s[name] == nil {
		s[name] = &share{}
	}
	s[name].add(right)
}

// rows gives them in the order wanted. Names that are counted but not in
// it come after, by the alphabet, so nothing is hidden when the game
// gets a new one. Names in the order that were never counted are left
// out.
func (s shares) rows(order ...string) []row {
	var out []row
	placed := map[string]bool{}
	for _, name := range order {
		if s[name] != nil {
			out = append(out, row{name, *s[name]})
			placed[name] = true
		}
	}
	for _, name := range sortedKeys(s) {
		if !placed[name] {
			out = append(out, row{name, *s[name]})
		}
	}
	return out
}

// rowsKept is how many different names a list of counts shows.
const rowsKept = 20

// mostFirst makes rows of plain counts, the largest first, and equal ones
// by the alphabet. What is past rowsKept is one row together: the names
// come from outside, and there is no end to how many can be made.
func mostFirst(counts map[string]int) []row {
	var out []row
	for _, name := range sortedKeys(counts) {
		out = append(out, row{name, share{All: counts[name]}})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Share.All > out[j].Share.All
	})
	if len(out) <= rowsKept {
		return out
	}
	rest := 0
	for _, r := range out[rowsKept:] {
		rest += r.Share.All
	}
	return append(out[:rowsKept], row{"andre", share{All: rest}})
}

func sortedKeys[V any](m map[string]V) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// daysBetween is how many days there are between two dates (YYYY-MM-DD),
// none for a day and the next. It is 0 when there is no first date.
func daysBetween(first, second string) int {
	from, err1 := time.Parse(time.DateOnly, first)
	to, err2 := time.Parse(time.DateOnly, second)
	if err1 != nil || err2 != nil {
		return 0
	}
	// both in UTC, where every day has 24 hours
	return max(0, int(to.Sub(from).Hours()/24)-1)
}

// median is the one in the middle when all stand in order (of two in the
// middle, the larger), or 0 when there are none. A few that are far off
// do not move it, as they would an average.
func median(v []int) int {
	if len(v) == 0 {
		return 0
	}
	s := append([]int(nil), v...)
	sort.Ints(s)
	return s[len(s)/2]
}
