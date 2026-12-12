package game

import "testing"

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
		{"none yet", answers(0), medalNone},
		{"nine right: too few to tell", answers(9), medalNone},
		{"ten right: bronze", answers(10), medalBronze},
		{"six of ten: over the hump, bronze",
			answers(10, 0, 1, 2, 3), medalBronze},
		{"five of ten: not over the hump",
			answers(10, 0, 1, 2, 3, 4), medalNone},
		{"twenty right: silver", answers(20), medalSilver},
		{"sixteen of twenty: silver (80 %)",
			answers(20, 0, 1, 2, 3), medalSilver},
		{"fifteen of twenty: bronze",
			answers(20, 0, 1, 2, 3, 4), medalBronze},
		{"thirty right: gold", answers(30), medalGold},
		{"27 of 30: gold (90 %)", answers(30, 0, 1, 2), medalGold},
		{"26 of 30: silver", answers(30, 0, 1, 2, 3), medalSilver},
		{"the wrong ones long ago: gold",
			answers(80, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10), medalGold},
	} {
		if got := medalOf(c.m); got != c.want {
			t.Errorf("%s: medal %d, want %d (right %d)", c.name, got, c.want, c.m.right)
		}
	}
}

func TestMasteryKeepsTheLastOnly(t *testing.T) {
	m := answers(100)
	if len(m.recent) != recentKept || m.right != 100 {
		t.Fatalf("kept %d answers and %d right, want %d and 100", len(m.recent), m.right, recentKept)
	}
}

func TestSurprise(t *testing.T) {
	for _, c := range []struct {
		r     float64
		times int
		word  string
	}{
		{0, 10, "Jackpot!"},
		{jackpotChance - 1e-9, 10, "Jackpot!"},
		{jackpotChance, 5, "Rått!"},
		{jackpotChance + fiveChance - 1e-9, 5, "Rått!"},
		{jackpotChance + fiveChance + 1e-9, 3, "Knallbra!"},
		{allLuck - doubleChance - 1e-9, 3, "Knallbra!"},
		{allLuck - doubleChance + 1e-9, 2, "Flott!"},
		{allLuck - 1e-9, 2, "Flott!"},
		{allLuck + 1e-9, 1, ""},
		{0.99, 1, ""},
	} {
		times, word := surprise(c.r)
		if times != c.times || word != c.word {
			t.Errorf("surprise(%v) = %d %q, want %d %q", c.r, times, word, c.times, c.word)
		}
	}
	// over many answers, about one in five is worth more
	luck := 0
	const n = 100000
	for i := 0; i < n; i++ {
		if times, _ := surprise(float64(i) / n); times > 1 {
			luck++
		}
	}
	if want := int(allLuck * n); luck < want-1 || luck > want+1 {
		t.Errorf("%d lucky of %d, want %d", luck, n, want)
	}
}

const allLuck = jackpotChance + fiveChance + tripleChance + doubleChance

func TestComboOf(t *testing.T) {
	// ×2 after 3 in a row, ×3 after 6, ×4 after 10, ×5 after 15
	want := map[int]int{0: 1, 2: 1, 3: 2, 5: 2, 6: 3, 9: 3, 10: 4,
		14: 4, 15: 5, 40: 5}
	for streak, c := range want {
		if got := comboOf(streak); got != c {
			t.Errorf("comboOf(%d) = %d, want %d", streak, got, c)
		}
	}
}

func TestQuickAfter(t *testing.T) {
	f := 1.0
	for i := 0; i < 3; i++ {
		f = quickAfter(f, true)
	}
	if want := quickStep * quickStep * quickStep; f < want-1e-9 || f > want+1e-9 {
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
