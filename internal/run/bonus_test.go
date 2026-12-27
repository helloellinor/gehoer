package run

import "testing"

// The round is settled by a whole name or by a letter that leads away from
// every name, and won only by the right one in time. A name that begins
// another is taken when it is right itself.
func TestBonus(t *testing.T) {
	const begun, lasts = 10, 4
	for _, c := range []struct {
		what    string
		names   []string
		typed   string // '<' takes a letter away
		at      float64
		settled bool
		want    BonusState
	}{
		{"nothing", []string{"c"}, "", 11, false, BonusSkipped},
		{"right", []string{"c"}, "c", 11, true, BonusWon},
		{"right at the last moment", []string{"c"}, "c", 14, true,
			BonusWon},
		{"right, too late", []string{"c"}, "c", 14.1, true, BonusSlow},
		{"on the way", []string{"fiss"}, "fi", 11, false, BonusWrong},
		{"the whole of it", []string{"fiss"}, "fiss", 11, true,
			BonusWon},
		{"away from it", []string{"fiss"}, "fe", 11, true, BonusWrong},
		{"another name", []string{"c"}, "d", 11, true, BonusWrong},
		{"the other spelling", []string{"b", "hess"}, "hess", 11, true,
			BonusWon},
		{"on the way to the other", []string{"b", "hess"}, "h", 11,
			false, BonusWrong},
		{"one that begins the other", []string{"e", "ess"}, "e", 11,
			true, BonusWon},
		{"taken back", []string{"fiss"}, "fi<<", 11, false,
			BonusSkipped},
		{"nothing to take back", []string{"c"}, "<c", 11, true,
			BonusWon},
		{"an accent taken back", []string{"ré"}, "ré<é", 11, true,
			BonusWon},
	} {
		b := NewBonus(c.names, begun, lasts)
		if !b.Open() || b.Ended() {
			t.Errorf("%s: not open from the start", c.what)
		}
		for _, r := range c.typed {
			if r == '<' {
				b.Rub(c.at)
			} else {
				b.Type(r, c.at)
			}
		}
		at, settled := b.Decided()
		if settled != c.settled || settled && at != c.at {
			t.Errorf("%s: settled %v at %v, want %v at %v", c.what,
				settled, at, c.settled, c.at)
		}
		b.End(c.at)
		if b.State != c.want || b.Open() || !b.Ended() {
			t.Errorf("%s: %q, want %q", c.what, b.State, c.want)
		}
	}
}

// The time left goes from all to nothing, and no further.
func TestBonusLeft(t *testing.T) {
	b := NewBonus([]string{"c"}, 10, 4)
	for now, want := range map[float64]float32{10: 1, 11: 0.75, 14: 0,
		20: 0} {
		if got := b.Left(now); got != want {
			t.Errorf("at %v: %v left, want %v", now, got, want)
		}
	}
	var none Bonus
	if none.Open() || none.Ended() {
		t.Error("the zero value is a round")
	}
}
