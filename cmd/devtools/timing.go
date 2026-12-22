package main

// What the frames of a screen come to, and when one build is slower than
// another. Only arithmetic: the frames come from page.go.

import (
	"fmt"
	"slices"
	"strings"
)

// timing is one screen's frames in milliseconds of the page's own work.
// What the graphics card does after a frame is handed over is not in it.
type timing struct {
	Mean  float64 `json:"mean_ms"`
	P95   float64 `json:"p95_ms"`
	Worst float64 `json:"worst_ms"`
	// the worst frame of the first visit after the page was opened, when
	// pictures are made and sounds unpacked; it is in none of the others
	First float64 `json:"first_visit_worst_ms"`
}

// timingOf sums up a screen's first visit and a later one.
func timingOf(first, later []float64) timing {
	return timing{
		Mean: mean(later), P95: percentile(later, 95),
		Worst: percentile(later, 100), First: percentile(first, 100),
	}
}

// percentile is the least value that p per cent of the values do not
// exceed; 100 is the largest.
func percentile(values []float64, p int) float64 {
	if len(values) == 0 {
		return 0
	}
	v := slices.Sorted(slices.Values(values))
	return v[max(0, (len(v)*p+99)/100-1)]
}

// middle is the median: one odd load does not move it.
func middle(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	v := slices.Sorted(slices.Values(values))
	half := len(v) / 2
	if len(v)%2 == 1 {
		return v[half]
	}
	return (v[half-1] + v[half]) / 2
}

// fastest is the loads that count: all but the slowest third. Whatever
// else the machine is at makes a load slower, never faster, so a load
// that stands out as slow tells of the machine.
func fastest(values []float64) []float64 {
	v := slices.Sorted(slices.Values(values))
	return v[:len(v)-len(v)/3]
}

// spread is how much loads of one build differ: from the least to the
// largest, as a share of the middle.
func spread(values []float64) float64 {
	m := middle(values)
	if m == 0 {
		return 0
	}
	return (slices.Max(values) - slices.Min(values)) / m
}

// measure is one of the numbers of a timing, and the least difference
// between two builds that is told of: as a share, and in milliseconds.
type measure struct {
	name         string
	of           func(timing) float64
	share, least float64
}

// The mean of a second's frames is steady. The others hang on one or a
// few frames, so more is asked of them. The mean's least is what an
// iPhone 8, some four times slower, would take a quarter of a
// millisecond over, of the 16.7 it has for a frame. Asked for only 0.02
// on a busy Mac, two builds that did the same were told apart by 0.04.
var measures = []measure{
	{"mean", func(t timing) float64 { return t.Mean }, 0.10, 0.06},
	{"95 %", func(t timing) float64 { return t.P95 }, 0.25, 0.2},
	{"worst", func(t timing) float64 { return t.Worst }, 0.25, 1},
	{"first visit", func(t timing) float64 { return t.First }, 0.25, 1},
}

// slower reports whether now is slower than was by more than the noise:
// of the loads that count (fastest), every one of now took longer than
// every one of was, and the middle ones differ by the measure's least.
// Loads that are alike fall out in such an order by chance too, one time
// in 5 with three of each, but one in 33 with six: what is found with
// three is tried again (against.go), and it must be large as well:
// larger than noise too, the share that loads of one build differ by.
func (m measure) slower(was, now []float64, noise float64) bool {
	was, now = fastest(was), fastest(now)
	if len(was) == 0 || len(now) == 0 ||
		slices.Min(now) <= slices.Max(was) {
		return false
	}
	more := middle(now) - middle(was)
	return more >= m.least && more >= max(m.share, noise)*middle(was)
}

// loaded is one load of a page: when its first frame was drawn, in
// milliseconds, the screens' timings, the frames in which memory was
// collected, in milliseconds, and what went wrong.
type loaded struct {
	firstFrame  float64
	screens     map[spot]timing
	collections []float64
	errors      int
}

// collected sums up the collections of the usual load: how many, and
// the lightest and the heaviest frame that one fell in. Those are whole
// frames, with all else they did: the lightest tells most of the
// collector. The heaviest is the phone's first turn, when the pictures
// are made anew.
func collected(loads []loaded) (times, lightest, heaviest float64) {
	var n, low, high []float64
	for _, l := range loads {
		n = append(n, float64(len(l.collections)))
		if len(l.collections) > 0 {
			low = append(low, slices.Min(l.collections))
			high = append(high, slices.Max(l.collections))
		}
	}
	return middle(n), middle(low), middle(high)
}

// collections says it in a line; with two builds, the one → the other.
func collections(builds ...[]loaded) string {
	var n, low, high []string
	for _, loads := range builds {
		times, lightest, heaviest := collected(loads)
		n = append(n, fmt.Sprintf("%.0f", times))
		low = append(low, fmt.Sprintf("%.1f", lightest))
		high = append(high, fmt.Sprintf("%.1f", heaviest))
	}
	const to = " → "
	return fmt.Sprintf("memory collected, times a load: %s; the frames "+
		"it fell in, ms: lightest %s, heaviest %s",
		strings.Join(n, to), strings.Join(low, to),
		strings.Join(high, to))
}

// valuesOf are one screen's values of one measure, a value to each load.
func valuesOf(loads []loaded, s spot, m measure) []float64 {
	var v []float64
	for _, l := range loads {
		v = append(v, m.of(l.screens[s]))
	}
	return v
}

// middleOf is a screen's timing over the loads that count, the middle
// value of each measure.
func middleOf(loads []loaded, s spot) timing {
	var v [4]float64
	for i, m := range measures {
		v[i] = middle(fastest(valuesOf(loads, s, m)))
	}
	return timing{v[0], v[1], v[2], v[3]}
}

// noise is how much the loads that count of one and the same build
// differ in a measure: one share for each screen of each build. What
// differs between two builds must be larger than this.
func noise(m measure, builds ...[]loaded) []float64 {
	var v []float64
	for _, loads := range builds {
		for _, s := range spots() {
			v = append(v, spread(fastest(valuesOf(loads, s, m))))
		}
	}
	return v
}

// difference is one number that one build is slower or faster by.
type difference struct {
	spot     spot
	measure  measure
	was, now float64
}

// differences are where the loads of now are slower than those of was,
// by more than the noise. Turn the two about to find what is faster.
func differences(was, now []loaded) []difference {
	var all []difference
	usual := map[string]float64{} // the noise on a usual screen
	for _, m := range measures {
		usual[m.name] = middle(noise(m, was, now))
	}
	for _, s := range spots() {
		for _, m := range measures {
			w, n := valuesOf(was, s, m), valuesOf(now, s, m)
			if m.slower(w, n, usual[m.name]) {
				all = append(all, difference{s, m,
					middle(fastest(w)), middle(fastest(n))})
			}
		}
	}
	return all
}
