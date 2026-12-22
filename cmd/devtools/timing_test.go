package main

import "testing"

type ms = []float64

func TestPercentile(t *testing.T) {
	twenty := make(ms, 20)
	for i := range twenty {
		twenty[i] = float64(20 - i) // 20 down to 1: not in order
	}
	for _, c := range []struct {
		p    int
		want float64
	}{{95, 19}, {100, 20}, {50, 10}, {1, 1}, {0, 1}} {
		if got := percentile(twenty, c.p); got != c.want {
			t.Errorf("percentile %d of 1–20: %v, want %v",
				c.p, got, c.want)
		}
	}
	if twenty[0] != 20 {
		t.Error("percentile sorted the values it was given")
	}
	if got := percentile(nil, 95); got != 0 {
		t.Errorf("percentile of nothing: %v", got)
	}
}

func TestCollected(t *testing.T) {
	n, low, high := collected([]loaded{
		{collections: ms{5, 80}}, {collections: ms{6, 7, 90}},
		{collections: ms{70, 4}},
	})
	if n != 2 || low != 5 || high != 80 {
		t.Errorf("collected: %v times, %v to %v", n, low, high)
	}
	if n, low, high = collected([]loaded{{}}); n+low+high != 0 {
		t.Error("collected of a load with none is not 0")
	}
}

func TestMiddleAndSpread(t *testing.T) {
	if got := middle(ms{9, 1, 2}); got != 2 {
		t.Errorf("middle of three: %v", got)
	}
	if got := middle(ms{4, 1, 2, 9}); got != 3 {
		t.Errorf("middle of four: %v", got)
	}
	if got := spread(ms{9, 10, 11}); got != 0.2 {
		t.Errorf("spread: %v", got)
	}
	if spread(nil) != 0 || spread(ms{0, 0}) != 0 {
		t.Error("spread of nothing is not 0")
	}
}

func TestSlower(t *testing.T) {
	m := measure{share: 0.10, least: 0.02}
	for _, c := range []struct {
		name     string
		was, now ms
		want     bool
	}{
		{"every load slower",
			ms{1, 1.1, 1.05}, ms{1.3, 1.2, 1.25}, true},
		{"one load as fast as before",
			ms{1, 1.1, 1.05}, ms{1.3, 1.04, 1.4}, false},
		{"every load slower, but for one of the base's, disturbed",
			ms{1, 9, 1.05}, ms{1.3, 1.2, 1.25}, true},
		{"the same, but for one load, disturbed",
			ms{1, 1.1, 1.05}, ms{1, 1.05, 9}, false},
		{"every load slower, by less than a tenth",
			ms{1, 1.01, 1.02}, ms{1.05, 1.06, 1.07}, false},
		{"more than a tenth, but of next to nothing",
			ms{0.01, 0.01, 0.01}, ms{0.02, 0.02, 0.02}, false},
		{"faster",
			ms{1.3, 1.2, 1.25}, ms{1, 1.1, 1.05}, false},
		{"nothing timed", nil, nil, false},
	} {
		if got := m.slower(c.was, c.now, 0.05); got != c.want {
			t.Errorf("%s: slower is %v", c.name, got)
		}
	}
	if m.slower(ms{1, 1.1, 1.05}, ms{1.3, 1.2, 1.25}, 0.3) {
		t.Error("slower by less than the noise, and told of")
	}
	// the mean's own limits, by two comparisons made 2026-12-22
	m = measures[0]
	if m.slower(ms{0.17, 0.17, 0.17}, ms{0.21, 0.21, 0.21}, 0.12) {
		t.Error("two builds that do the same are told apart")
	}
	if !m.slower(ms{0.69, 0.69, 0.69}, ms{0.83, 0.83, 0.83}, 0.12) {
		t.Error("0.15 ms more a frame is not seen")
	}
}

// alike are loads of a build where every screen has the same timing.
func alike(of ...timing) []loaded {
	var all []loaded
	for _, t := range of {
		l := loaded{screens: map[spot]timing{}}
		for _, s := range spots() {
			l.screens[s] = t
		}
		all = append(all, l)
	}
	return all
}

func TestDifferences(t *testing.T) {
	three := []timing{
		{0.2, 0.3, 5, 10}, {0.21, 0.4, 6, 10}, {0.2, 0.3, 5, 11},
	}
	was, now := alike(three...), alike(three...)
	if d := differences(was, now); len(d) != 0 {
		t.Fatalf("the same build differs: %v", d)
	}
	spel := spot{"Spel", true}
	for i := range now {
		slow := now[i].screens[spel]
		slow.Mean += 0.1
		now[i].screens[spel] = slow
	}
	d := differences(was, now)
	if len(d) != 1 || d[0].spot != spel || d[0].measure.name != "mean" {
		t.Fatalf("Spel's mean is half as slow again; found %v", d)
	}
	if d := differences(now, was); len(d) != 0 {
		t.Fatalf("faster is taken for slower: %v", d)
	}
	if got := middleOf(was, spel); got != three[0] {
		t.Errorf("middleOf: %v", got)
	}
}
