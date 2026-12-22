package praise

import (
	"slices"
	"testing"
)

// The cases are those of the game's TestGain, which were written on the
// code this came from.
func TestRunGain(t *testing.T) {
	const none, record, near = NoNews, NewRecord, RecordNear
	for _, c := range []struct {
		name    string
		cheered bool
		best    int
		gains   []int
		want    []News
	}{
		{"the first run has no record to beat", true, 0,
			[]int{100, 200}, []News{none, none}},
		{"near, then past", true, 300, []int{200, 60, 40, 1, 50},
			[]News{none, near, none, record, none}},
		{"near is 85 of 100", true, 1000, []int{849, 1},
			[]News{none, near}},
		{"past in one leap: no chase", true, 300, []int{400, 10},
			[]News{record, none}},
		{"level with it is not past it", true, 200, []int{200},
			[]News{near}},
		{"a record of 200 is worth a cheer", true, 200, []int{201},
			[]News{record}},
		{"one of 199 is not, but is chased", true, 199,
			[]int{190, 10}, []News{near, none}},
		{"a lesson's is kept quietly", false, 300,
			[]int{290, 20}, []News{none, none}},
	} {
		r := Run{Best: c.best}
		sum := 0
		var got []News
		for _, points := range c.gains {
			sum += points
			got = append(got, r.Gain(points, c.cheered))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
		if r.Score != sum || r.Record != (c.best > 0 && sum > c.best) {
			t.Errorf("%s: ends with %+v", c.name, r)
		}
	}
}

func TestNearlyBeaten(t *testing.T) {
	for _, c := range []struct {
		run  Run
		want bool
	}{
		{Run{Score: 80, Best: 100}, true}, // a fifth short
		{Run{Score: 79, Best: 100}, false},
		{Run{Score: 99, Best: 100}, true},
		{Run{Score: 100, Best: 100}, false}, // level: nothing left
		{Run{Score: 120, Best: 100, Record: true}, false},
		{Run{Score: 50}, false}, // no record
	} {
		if got := c.run.NearlyBeaten(); got != c.want {
			t.Errorf("%+v: %v", c.run, got)
		}
	}
}
