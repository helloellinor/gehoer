package game

import "testing"

// The silent turns begin and end with the right tones, yours come twice, and
// stop ends them at once. A comparison that is played takes their place.
func TestSilentTurns(t *testing.T) {
	var c comparison
	if c.yoursNow(10) || c.silentNow(10) {
		t.Error("yours stand there with no comparison")
	}
	c.startSilent(100)
	for i, yours := range []bool{false, true, false, true, false, false} {
		for _, into := range []float64{0.01, silentTurn - 0.01} {
			now := 100 + float64(i)*silentTurn + into
			if c.yoursNow(now) != yours {
				t.Errorf("after %.2f s: yours %v, want %v",
					now-100, !yours, yours)
			}
			if want := i < 2*silentTimes; c.silentNow(now) != want {
				t.Errorf("after %.2f s: going %v, want %v",
					now-100, !want, want)
			}
		}
	}
	if c.playing() {
		t.Error("the silent turns are taken for a comparison played")
	}
	c.stop()
	if at := 100 + 1.5*silentTurn; c.yoursNow(at) || c.silentNow(at) {
		t.Error("they go on after stop")
	}
	c.startSilent(100)
	c.start(nil, 0)
	if c.silentNow(101) {
		t.Error("they go on under a comparison that is played")
	}
}
