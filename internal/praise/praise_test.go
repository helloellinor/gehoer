package praise

import (
	"math"
	"testing"
)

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
		l := surprise(c.r)
		if l.Times() != c.times || l.Word() != c.word {
			t.Errorf("surprise(%v) = %d %q, want %d %q", c.r,
				l.Times(), l.Word(), c.times, c.word)
		}
	}
	// over many answers, about one in twenty is worth more
	luck := 0
	const n = 100000
	for i := 0; i < n; i++ {
		if surprise(float64(i)/n).Times() > 1 {
			luck++
		}
	}
	if want := int(allLuck * n); luck < want-1 || luck > want+1 {
		t.Errorf("%d lucky of %d, want %d", luck, n, want)
	}
}

const allLuck = jackpotChance + fiveChance + tripleChance + doubleChance

// Luck strikes one right answer in twenty, as the comment over the
// chances says. It is chosen, not measured: whoever changes a chance
// should change the comment, and this, on purpose.
func TestLuckIsOneInTwenty(t *testing.T) {
	sum := 0.0
	for _, l := range levels {
		sum += l.chance
	}
	if math.Abs(sum-0.05) > 1e-12 {
		t.Errorf("the chances add up to %v, want 0.05", sum)
	}
}

func TestCombo(t *testing.T) {
	// ×2 after 3 in a row, ×3 after 6, ×4 after 10, ×5 after 15
	want := map[int]int{0: 1, 2: 1, 3: 2, 5: 2, 6: 3, 9: 3, 10: 4,
		14: 4, 15: 5, 40: 5}
	for streak, c := range want {
		if got := Combo(streak); got != c {
			t.Errorf("Combo(%d) = %d, want %d", streak, got, c)
		}
	}
}
