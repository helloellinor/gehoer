package game

import "testing"

// A key that sounds as the finger comes onto it, between two frames, does
// not sound again there or in the frame that follows.
func TestSlideSoundsEachKeyOnce(t *testing.T) {
	var p piano3D
	p.hold(4) // the frame saw the finger here
	for i, c := range []struct {
		key    int
		sounds bool
	}{
		{-1, false}, // off the keys
		{4, false},  // where it was
		{5, true},
		{5, false}, // still there
		{4, false}, // back again: held since the frame
		{5, false}, // and has sounded in this frame
		{6, true},
	} {
		if got := p.slidOnto(c.key); got != c.sounds {
			t.Errorf("step %d, key %d: sounds %v", i, c.key, got)
		}
	}
	if !p.sounded[5] || !p.sounded[6] || p.sounded[4] {
		t.Error("the frame would sound the wrong keys again")
	}
	p.hold(6)
	if p.sounded[6] {
		t.Error("the next frame would strike the key silently too")
	}
	if !p.slidOnto(5) {
		t.Error("a key slid back onto after a frame is silent")
	}
}
