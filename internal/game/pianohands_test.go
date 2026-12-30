package game

import "testing"

// Of several fingers the frame follows the first. When that lifts, Android
// has the next one in its place: the key under it was struck as it came
// down, and is not struck again.
func TestNextFingerStrikesNoKeyAgain(t *testing.T) {
	const none = -1
	type frame struct {
		held    int   // the key under the first finger
		taps    []int // the keys tapped, none for a button
		fingers int   // on the screen
		struck  bool  // the held key is struck, besides the taps
	}
	for name, frames := range map[string][]frame{
		"the first finger lifts": {
			{4, []int{4}, 1, false}, {4, []int{7}, 2, false},
			{7, nil, 1, false}, {7, nil, 1, false}},
		"both come at once": {
			{4, []int{4, 7}, 2, false}, {7, nil, 1, false}},
		"three, lifted in turn": {
			{4, []int{4}, 1, false}, {4, []int{7, 9}, 3, false},
			{7, nil, 2, false}, {9, nil, 1, false}},
		"the next one slides on": {
			{4, []int{4}, 1, false}, {4, []int{7}, 2, false},
			{7, nil, 1, false}, {8, nil, 1, true},
			{7, nil, 1, true}},
		"the second lifts, and the first slides to its key": {
			{4, []int{4}, 1, false}, {4, []int{7}, 2, false},
			{4, nil, 1, false}, {7, nil, 1, true}},
		"both lift, and one slides in from beside the keys": {
			{4, []int{4}, 1, false}, {4, []int{7}, 2, false},
			{none, nil, 0, false}, {none, nil, 1, false},
			{7, nil, 1, true}},
		// Android gives a new finger the lowest free number, so it
		// comes in ahead of the one already down
		"a new finger taps ahead of the one that holds": {
			{0, []int{0}, 1, false}, {0, []int{4}, 2, false},
			{4, nil, 1, false}, {2, []int{2}, 2, false},
			{4, nil, 1, false}, {2, []int{2}, 2, false},
			{4, nil, 1, false}},
		"and the one behind it lifts first": {
			{4, []int{4}, 1, false}, {2, []int{2}, 2, false},
			{2, nil, 1, false}, {4, nil, 1, true}},
		"it lifts, and the one that held slides": {
			{4, []int{4}, 1, false}, {2, []int{2}, 2, false},
			{4, nil, 1, false}, {5, nil, 1, true},
			{4, nil, 1, true}},
		"it taps a button, twice": {
			{4, []int{4}, 1, false}, {none, []int{none}, 2, false},
			{none, nil, 2, false}, {4, nil, 1, false},
			{none, []int{none}, 2, false}, {4, nil, 1, false},
			{5, nil, 1, true}, {4, nil, 1, true}},
		"the one that held lifts, and the button's slides": {
			{4, []int{4}, 1, false}, {none, []int{none}, 2, false},
			{none, nil, 1, false}, {4, nil, 1, true}},
		"the button's lifts within a frame's time": {
			{4, []int{4}, 1, false}, {4, []int{none}, 1, false},
			{4, nil, 1, false}, {5, nil, 1, true}},
		"one slides off the keys, and back": {
			{4, []int{4}, 1, false}, {none, nil, 1, false},
			{4, nil, 1, true}},
		"one slides off and back while another holds": {
			{4, []int{4}, 1, false}, {4, []int{7}, 2, false},
			{none, nil, 2, false}, {4, nil, 2, true}},
		"one finger taps two keys within a frame's time": {
			{4, []int{4}, 1, false}, {2, []int{2}, 1, false},
			{4, nil, 1, true}},
		"one finger slides, and back": {
			{4, []int{4}, 1, false}, {5, nil, 1, true},
			{4, nil, 1, true}},
		"a mouse, which is no finger": {
			{4, []int{4}, 0, false}, {5, nil, 0, true},
			{4, nil, 0, true}},
	} {
		var p piano3D
		p.hold(none)
		for i, f := range frames {
			var tapped [24]bool
			aside := false
			for _, k := range f.taps {
				if k == none {
					aside = true
				} else {
					tapped[k] = true
				}
			}
			if got := p.cameOnto(f.held, &tapped, aside,
				f.fingers); got != f.struck {
				t.Errorf("%s, frame %d: key %d struck %v", name,
					i, f.held, got)
			}
			p.hold(f.held)
		}
	}
}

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
