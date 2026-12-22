package splash

import (
	"math"
	"testing"

	"gehoer/internal/look"
)

// The timings are CSS's own, so the game's opening and the web page's
// move alike: they start at 0, end at 1 and never go back.
func TestTimings(t *testing.T) {
	for name, f := range map[string]func(float64) float64{
		"ease": ease, "sweepEase": sweepEase} {
		start, end := f(0), f(1)
		if math.Abs(start) > 1e-6 || math.Abs(end-1) > 1e-6 {
			t.Errorf("%s goes from %v to %v, want 0 to 1",
				name, start, end)
		}
		before := start
		for i := 1; i <= 100; i++ {
			now := f(float64(i) / 100)
			if now < before {
				t.Errorf("%s goes back at %d %%", name, i)
			}
			before = now
		}
	}
	// half way through its time, CSS's «ease» is 80 % done
	if got := ease(0.5); math.Abs(got-0.8024) > 0.0001 {
		t.Errorf("ease at a half is %.4f, want 0.8024", got)
	}
}

// The opening picture covers the game until its sweep is over, and does
// not go before the sweep has begun: the player never sees a half loaded
// game.
func TestClosed(t *testing.T) {
	l := &Screen{}
	if !l.Closed(1000) {
		t.Error("the game is shown before the sweep has begun")
	}
	l.sweepAt = 10
	if !l.Closed(10.1) {
		t.Error("the game is shown in the middle of the sweep")
	}
	if l.Closed(12) {
		t.Error("the game is still covered two seconds later")
	}
}

// The picture fits on the screen, whichever way the phone is held.
func TestIntroBoxFits(t *testing.T) {
	w, h := look.ScreenWidth, look.ScreenHeight
	defer func() { look.ScreenWidth, look.ScreenHeight = w, h }()
	for _, s := range [][2]float32{{1200, 800}, {1733, 800},
		{800, 1733}} {
		look.ScreenWidth, look.ScreenHeight = s[0], s[1]
		b := introBox(0)
		if b.X < 0 || b.Y < 0 || b.X+b.Width > s[0] ||
			b.Y+b.Height > s[1] {
			t.Errorf("on a screen of %v it lies at %v", s, b)
		}
		if middle := b.X + b.Width/2; middle != s[0]/2 {
			t.Errorf("on a screen of %v its middle is at %v",
				s, middle)
		}
	}
}
