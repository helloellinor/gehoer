package piano

import "testing"

func TestRangeOf(t *testing.T) {
	cases := []struct {
		what        string
		n           int
		bass, under bool
		want        Range
	}{
		{"upright", 1, false, false, Range{60, 71}},
		{"lying", 2, false, false, Range{60, 83}},
		{"upright, no room under", 1, false, true, Range{60, 71}},
		{"lying, an octave under", 2, false, true, Range{48, 71}},
		{"bass upright", 1, true, false, Range{48, 59}},
		{"bass lying", 2, true, false, Range{36, 59}},
		{"bass lying, under", 2, true, true, Range{36, 59}},
	}
	for _, c := range cases {
		got := RangeOf(c.n, c.bass, c.under)
		if got != c.want {
			t.Errorf("%s: %v, want %v", c.what, got, c.want)
		}
		// the keys drawn and the tones they stand for are as many
		if n := got.Hi - got.Lo + 1; n != len(OctaveKeys[c.n]) {
			t.Errorf("%s: %d tones on %d keys", c.what, n,
				len(OctaveKeys[c.n]))
		}
	}
}

func TestRangeKey(t *testing.T) {
	r := Range{60, 71}
	cases := []struct {
		midi, key int
		shade     Shade
	}{
		{60, 0, On}, {71, 11, On}, // the ends have keys
		{59, 11, Below}, {72, 0, Above},
		{40, 4, Below}, {90, 6, Above}, // more than one octave off
	}
	for _, c := range cases {
		if k := r.Key(c.midi); k != c.key {
			t.Errorf("tone %d: key %d, want %d", c.midi, k, c.key)
		}
		if s := r.Shade(c.midi); s != c.shade {
			t.Errorf("tone %d: shade %d, want %d", c.midi, s,
				c.shade)
		}
	}
}

// A light shows to all, or only to who may see it, and goes out in time.
func TestLightsLit(t *testing.T) {
	var l Lights
	l.Strike(Stroke{Key: 3, Until: 12}, 10)
	l.Strike(Stroke{Key: 5, Until: 12, Open: true}, 10)
	cases := []struct {
		what string
		key  int
		all  bool
		now  float64
		want bool
	}{
		{"hidden", 3, false, 11, false},
		{"shown", 3, true, 11, true},
		{"open", 5, false, 11, true},
		{"over", 3, true, 12, false},
		{"another key", 4, true, 11, false},
	}
	for _, c := range cases {
		if got := l.Lit(c.key, c.all, c.now); got != c.want {
			t.Errorf("%s: lit %v, want %v", c.what, got, c.want)
		}
	}
	l.Clear()
	if l.Lit(5, true, 11) {
		t.Error("lit after Clear")
	}
}

// Two tones on one key at once: it goes down, up for a moment and down
// again, and takes the second tone's shade only then.
func TestLightsStruckAgain(t *testing.T) {
	var l Lights
	l.Strike(Stroke{Key: 0, Until: 10.1}, 10)
	l.Strike(Stroke{Key: 0, Until: 10.1, Shade: Above}, 10)
	const again = 10 + againGap
	if l.Lifted(0, again-0.01) || l.Shade(0, again-0.01) != On {
		t.Error("the second stroke came too early")
	}
	if !l.Lifted(0, again+0.01) || l.Shade(0, again+0.01) != Above {
		t.Error("no second stroke")
	}
	if l.Lifted(0, again+againLift+0.01) {
		t.Error("still up after the second stroke")
	}
	// it is down long enough to be seen, though both tones are over
	if !l.Lit(0, true, again+againLift+0.05) {
		t.Error("not held after the second stroke")
	}
}

// An open tone on a key that is down holds it over: no bounce, the longer
// time, and the shade it had.
func TestLightsHeldOver(t *testing.T) {
	var l Lights
	l.Strike(Stroke{Key: 7, Until: 11, Open: true, Shade: Below}, 10)
	l.Strike(Stroke{Key: 7, Until: 12, Open: true}, 10.9)
	if !l.Lit(7, false, 11.5) {
		t.Error("let up between the chords")
	}
	for now := 10.9; now < 12; now += 0.01 {
		if l.Lifted(7, now) {
			t.Fatalf("bounced at %.2f", now)
		}
	}
	if s := l.Shade(7, 11.5); s != Below {
		t.Errorf("shade %d, want %d", s, Below)
	}
	l.Strike(Stroke{Key: 7, Until: 11, Open: true}, 11)
	if !l.Lit(7, false, 11.5) {
		t.Error("a shorter tone cut the longer one off")
	}
}
