package drill

import "testing"

// answers makes a mastery from a run of answers, oldest first: n of them,
// right unless their place is in wrong.
func answers(n int, wrong ...int) Mastery {
	var m Mastery
	bad := map[int]bool{}
	for _, w := range wrong {
		bad[w] = true
	}
	for i := 0; i < n; i++ {
		m.Add(!bad[i])
	}
	return m
}

func TestMedalOf(t *testing.T) {
	for _, c := range []struct {
		name string
		m    Mastery
		want int
	}{
		{"none yet", answers(0), MedalNone},
		{"nine right: too few to tell", answers(9), MedalNone},
		{"ten right: bronze", answers(10), MedalBronze},
		{"six of ten: over the hump, bronze",
			answers(10, 0, 1, 2, 3), MedalBronze},
		{"five of ten: not over the hump",
			answers(10, 0, 1, 2, 3, 4), MedalNone},
		{"twenty right: silver", answers(20), MedalSilver},
		{"sixteen of twenty: silver (80 %)",
			answers(20, 0, 1, 2, 3), MedalSilver},
		{"fifteen of twenty: bronze",
			answers(20, 0, 1, 2, 3, 4), MedalBronze},
		{"thirty right: gold", answers(30), MedalGold},
		{"27 of 30: gold (90 %)", answers(30, 0, 1, 2), MedalGold},
		{"26 of 30: silver", answers(30, 0, 1, 2, 3), MedalSilver},
		{"the wrong ones long ago: gold",
			answers(80, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10),
			MedalGold},
	} {
		if got := c.m.Medal(); got != c.want {
			t.Errorf("%s: medal %d, want %d (right %d)", c.name,
				got, c.want, c.m.Right)
		}
	}
}

func TestMasteryKeepsTheLastOnly(t *testing.T) {
	m := answers(100)
	if len(m.Recent) != recentKept || m.Right != 100 {
		t.Fatalf("kept %d answers and %d right, want %d and 100",
			len(m.Recent), m.Right, recentKept)
	}
}
