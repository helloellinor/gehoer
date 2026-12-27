package drill

import "testing"

// TestSpacingARTS: a missed interval is held for D questions, then
// comes first; a slow right one comes before a quick right one; a very
// quick one (under r) gets no priority at all.
func TestSpacingARTS(t *testing.T) {
	var s Spacing
	choices := []int{4, 7, 9, 12}
	pool := []int{0, 1, 2, 3}
	s.After(4, true, 6.0, 1) // right, slow
	s.After(7, true, 2.5, 2) // right, quick
	s.After(9, true, 1.0, 3) // right, under r: no priority
	s.After(12, false, 0, 4) // wrong

	if !s.Held(12, 5) || s.Held(12, 6) {
		t.Fatal("the missed one is held for 2 questions only")
	}
	if c, ok := s.Due(pool, choices, 5); !ok || c != 0 {
		t.Fatalf("after 5: choice %d %v, want 0 (slow 4)", c, ok)
	}
	if c, ok := s.Due(pool, choices, 7); !ok || c != 3 {
		t.Fatalf("after 7: choice %d %v, want 3 (missed 12)", c, ok)
	}
	slow, quick := s.last[4], s.last[7]
	if slow.priority(10) <= quick.priority(10) {
		t.Fatal("the slow one must come before the quick one")
	}
	if p := s.last[9].priority(20); p >= 0 {
		t.Fatalf("under r: priority %.2f, want below 0", p)
	}
}

// TestQuick: an answer is quick up to r, the same r that keeps an interval
// from coming back.
func TestQuick(t *testing.T) {
	for thought, want := range map[float64]bool{
		0: true, 1.69: true, 1.7: false, 5: false} {
		if Quick(thought) != want {
			t.Errorf("%v s: quick %v", thought, !want)
		}
		back := spaced{thought: thought}.priority(20) > 0
		if want && back {
			t.Errorf("%v s: quick, and comes back", thought)
		}
	}
}
