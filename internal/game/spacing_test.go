package game

import "testing"

// TestSpacingARTS: a missed interval is held for D questions, then
// comes first; a slow right one comes before a quick right one; a very
// quick one (under r) gets no priority at all.
func TestSpacingARTS(t *testing.T) {
	var b blitz
	choices := []int{4, 7, 9, 12}
	pool := []int{0, 1, 2, 3}
	b.spaceAfter(4, true, 6.0, 1) // right, slow
	b.spaceAfter(7, true, 2.5, 2) // right, quick
	b.spaceAfter(9, true, 1.0, 3) // right, under r: no priority
	b.spaceAfter(12, false, 0, 4) // wrong

	if !b.held(12, 5) || b.held(12, 6) {
		t.Fatal("the missed one is held for 2 questions only")
	}
	if c, ok := b.dueOf(pool, choices, 5); !ok || c != 0 {
		t.Fatalf("after 5: choice %d %v, want 0 (slow 4)", c, ok)
	}
	if c, ok := b.dueOf(pool, choices, 7); !ok || c != 3 {
		t.Fatalf("after 7: choice %d %v, want 3 (missed 12)", c, ok)
	}
	slow, quick := b.spacing[4], b.spacing[7]
	if slow.priority(10) <= quick.priority(10) {
		t.Fatal("the slow one must come before the quick one")
	}
	if p := b.spacing[9].priority(20); p >= 0 {
		t.Fatalf("under r: priority %.2f, want below 0", p)
	}
}

// TestSpacingLearnt: a level is learnt when every interval was asked,
// the last answer right and quicker than r; one unasked, one wrong or
// one slow keeps it.
func TestSpacingLearnt(t *testing.T) {
	var b blitz
	b.spaceAfter(4, true, 1.0, 1)
	if b.learnt([]int{4, 7}) {
		t.Fatal("7 was never asked")
	}
	b.spaceAfter(7, true, 1.2, 2)
	if b.spacing[7].priority(2) >= 0 {
		t.Fatal("just answered: inside the delay, below 0")
	}
	if !b.learnt([]int{4, 7}) {
		t.Fatal("both right and quick: learnt")
	}
	b.spaceAfter(7, true, 5.0, 3)
	if b.learnt([]int{4, 7}) {
		t.Fatal("7 slow, just answered: not learnt")
	}
	b.spaceAfter(7, false, 0, 7)
	if b.learnt([]int{4, 7}) {
		t.Fatal("7 wrong: not learnt")
	}
}
