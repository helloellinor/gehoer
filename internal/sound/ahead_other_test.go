//go:build !tinyweb

package sound

import (
	"testing"
	"time"
)

// A recording unpacked on the thread is the same as one unpacked at once,
// is there only once, and is gone when it is dropped.
func TestUnpackedOnTheThread(t *testing.T) {
	t.Chdir("../..")
	const path = "assets/stemme/bra.mp3"
	want := LoadClip(path)
	unpackAhead(path, false)
	settled(t)
	w, s, ok := unpackedAhead(path)
	if !ok || s.Stream.Buffer != nil {
		t.Fatal("not unpacked, or a sound made unasked")
	}
	defer unload(w, s)
	length, onset, _ := measure(w)
	if length != want.Length || onset != want.Onset() {
		t.Errorf("%v s, strikes at %v; want %v and %v", length, onset,
			want.Length, want.Onset())
	}
	if _, _, ok := unpackedAhead(path); ok {
		t.Error("taken twice")
	}
	for _, withSound := range []bool{false, true} {
		unpackAhead(path, withSound)
		dropAhead(path)
		settled(t)
		if _, _, ok := unpackedAhead(path); ok {
			t.Error("there after it was dropped")
		}
	}
	// the sound too is the same as one made at once: none, where there is
	// no sound device
	unpackAhead(path, true)
	settled(t)
	w2, made, ok := unpackedAhead(path)
	had := want.snd.Stream.Buffer != nil
	if !ok || (made.Stream.Buffer != nil) != had ||
		made.FrameCount != want.snd.FrameCount {
		t.Errorf("a sound of %d frames, want %d", made.FrameCount,
			want.snd.FrameCount)
	}
	unload(w2, made)
}

// settled waits till the thread has no more to do.
func settled(t *testing.T) {
	t.Helper()
	for range 500 {
		aheads.Lock()
		running := aheads.running
		aheads.Unlock()
		if !running {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the thread never got done")
}
