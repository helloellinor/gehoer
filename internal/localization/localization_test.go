package localization

import "testing"

// The game starts in the system's language where the platform can tell
// it, and else in nynorsk. Not every platform answers both questions.
func TestSystemLanguage(t *testing.T) {
	yes, no := func() bool { return true }, func() bool { return false }
	for _, c := range []struct {
		bokmal, english, french func() bool
		want                    *Language
	}{
		{nil, nil, nil, Nynorsk},
		{nil, nil, no, Nynorsk}, // the Mac, which asks for French only
		{nil, nil, yes, French},
		{yes, nil, nil, Bokmal},
		{no, nil, nil, Nynorsk},
		{yes, no, no, Bokmal}, // the browser, and Android
		{no, yes, no, English},
		{no, no, yes, French},
		{no, no, no, Nynorsk},
	} {
		got := SystemLanguage(c.bokmal, c.english, c.french)
		if got != c.want {
			t.Errorf("%s, want %s", got.Name, c.want.Name)
		}
	}
}

// The names of the intervals, one for each number of semitones: they
// are keys in the catalog and stand on the answer buttons, so each is
// written out here.
func TestIntervalName(t *testing.T) {
	names := []string{
		"prim", "vesle sekund", "stor sekund", "vesle ters",
		"stor ters", "rein kvart", "tritonus", "rein kvint",
		"vesle sekst", "stor sekst", "vesle septim", "stor septim",
		"rein oktav",
		"vesle sekund + oktav", "stor sekund + oktav",
		"vesle ters + oktav", "stor ters + oktav",
		"rein kvart + oktav", "tritonus + oktav",
		"rein kvint + oktav", "vesle sekst + oktav",
		"stor sekst + oktav", "vesle septim + oktav",
		"stor septim + oktav", "prim + 2 oktav",
	}
	for n, want := range names {
		if got := IntervalName(n); got != want {
			t.Errorf("%d semitones: %q, want %q", n, got, want)
		}
	}
	if got := IntervalName(-1); got != "ukjent intervall" {
		t.Errorf("-1 semitones: %q", got)
	}
}
