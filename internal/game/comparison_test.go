package game

import (
	"testing"

	"gehoer/internal/quiz"
)

// One part sounds at a time, each until the next begins and the last until
// the end; before and after, none.
func TestComparison(t *testing.T) {
	var c comparison
	if _, _, ok := c.sounding(0); ok || c.playing() {
		t.Error("none is started, and one is played")
	}
	c.start([]quiz.Part{{At: 2, Name: "a"}, {At: 5, Name: "b"}}, 9)
	for _, w := range []struct {
		now  float64
		name string
		end  float64
	}{{1.9, "", 0}, {2, "a", 5}, {4.9, "a", 5}, {5, "b", 9},
		{8.9, "b", 9}, {9, "", 0}} {
		part, end, ok := c.sounding(w.now)
		if part.Name != w.name || end != w.end || ok != (end > 0) {
			t.Errorf("at %v: %q until %v, want %q until %v", w.now,
				part.Name, end, w.name, w.end)
		}
	}
	// a tone struck as a part begins belongs to that part
	for at, want := range map[float64]float64{2: 5, 3: 5, 4.995: 9,
		5: 9} {
		if got := c.partEnd(at); got != want {
			t.Errorf("struck at %v: ends at %v, want %v", at, got,
				want)
		}
	}
	if !c.playing() {
		t.Error("rung out, and it does not stand")
	}
	if c.stop(); c.playing() {
		t.Error("stopped, and still played")
	}
}
