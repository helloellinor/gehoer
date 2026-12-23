package run

import (
	"slices"
	"testing"
)

// Next gives each tone once, when its moment has come, in the order they
// were added; those to come are left as they were.
func TestTimelineNext(t *testing.T) {
	var line Timeline
	for i, at := range []float64{1, 3, 1, 2} {
		line.Add(Event{At: at, Midi: 60 + i})
	}
	for _, c := range []struct {
		now  float64
		want []int
	}{{0.9, nil}, {1, []int{60, 62}}, {1, nil}, {5, []int{61, 63}}} {
		var got []int
		for e, ok := line.Next(c.now); ok; e, ok = line.Next(c.now) {
			got = append(got, e.Midi)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("at %v: %v, want %v", c.now, got, c.want)
		}
	}
	if !line.Empty() {
		t.Errorf("left: %v", line.Events)
	}
}

// A tone is overdue once its time is past, not at it, and not when it is
// handed to the sound already.
func TestTimelineOverdue(t *testing.T) {
	line := Timeline{Events: []Event{{At: 1, Sent: true}, {At: 2}}}
	for now, want := range map[float64]bool{1.5: false, 2: false,
		2.1: true} {
		if got := line.Overdue(now); got != want {
			t.Errorf("at %v: %v, want %v", now, got, want)
		}
	}
	if line.Clear(); line.Overdue(9) || !line.Empty() {
		t.Error("cleared, and a tone is left")
	}
}

// The end is the last tone's, whatever its place; with none, or when it is
// past, the time given.
func TestTimelineEnd(t *testing.T) {
	line := Timeline{Events: []Event{{At: 1}, {At: 3}, {At: 2}}}
	if a, b := line.End(0), line.End(4); a != 3 || b != 4 {
		t.Errorf("ends at %v and %v, want 3 and 4", a, b)
	}
	if got := new(Timeline).End(7); got != 7 {
		t.Errorf("empty, ends at %v, want 7", got)
	}
}
