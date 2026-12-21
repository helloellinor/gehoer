package game

import (
	"testing"

	"gehoer/internal/menus"
)

// answers makes a mastery from a run of answers, oldest first: n of them,
// right unless their place is in wrong.
func answers(n int, wrong ...int) mastery {
	var m mastery
	bad := map[int]bool{}
	for _, w := range wrong {
		bad[w] = true
	}
	for i := 0; i < n; i++ {
		m.add(!bad[i])
	}
	return m
}

func TestMedalOf(t *testing.T) {
	for _, c := range []struct {
		name string
		m    mastery
		want int
	}{
		{"none yet", answers(0), menus.MedalNone},
		{"nine right: too few to tell", answers(9), menus.MedalNone},
		{"ten right: bronze", answers(10), menus.MedalBronze},
		{"six of ten: over the hump, bronze",
			answers(10, 0, 1, 2, 3), menus.MedalBronze},
		{"five of ten: not over the hump",
			answers(10, 0, 1, 2, 3, 4), menus.MedalNone},
		{"twenty right: silver", answers(20), menus.MedalSilver},
		{"sixteen of twenty: silver (80 %)",
			answers(20, 0, 1, 2, 3), menus.MedalSilver},
		{"fifteen of twenty: bronze",
			answers(20, 0, 1, 2, 3, 4), menus.MedalBronze},
		{"thirty right: gold", answers(30), menus.MedalGold},
		{"27 of 30: gold (90 %)", answers(30, 0, 1, 2), menus.MedalGold},
		{"26 of 30: silver", answers(30, 0, 1, 2, 3), menus.MedalSilver},
		{"the wrong ones long ago: gold",
			answers(80, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10),
			menus.MedalGold},
	} {
		if got := medalOf(c.m); got != c.want {
			t.Errorf("%s: medal %d, want %d (right %d)", c.name,
				got, c.want, c.m.right)
		}
	}
}

func TestMasteryKeepsTheLastOnly(t *testing.T) {
	m := answers(100)
	if len(m.recent) != recentKept || m.right != 100 {
		t.Fatalf("kept %d answers and %d right, want %d and 100",
			len(m.recent), m.right, recentKept)
	}
}

// The luck and the combo are tested in internal/praise.

func TestQuickAfter(t *testing.T) {
	f := 1.0
	for i := 0; i < 3; i++ {
		f = quickAfter(f, true)
	}
	want := quickStep * quickStep * quickStep
	if f < want-1e-9 || f > want+1e-9 {
		t.Errorf("three right: %v, want %v", f, want)
	}
	for i := 0; i < 20; i++ {
		f = quickAfter(f, true)
	}
	if f != quickFloor {
		t.Errorf("many right: %v, want the floor %v", f, quickFloor)
	}
	if quickAfter(f, false) != 1 {
		t.Error("a wrong answer should give the whole time back")
	}
	if quickAfter(0, true) != quickStep {
		t.Error("the first right answer, from nothing kept: one step")
	}
}
