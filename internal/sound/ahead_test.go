package sound

import (
	"slices"
	"testing"
	"time"
)

// What is kept ready follows what is asked for: what is no longer wanted is
// thrown away, and what lies there is not unpacked again.
func TestKeep(t *testing.T) {
	unpack, drop := unpackAhead, dropAhead
	defer func() {
		unpackAhead, dropAhead, kept = unpack, drop, map[string]bool{}
	}()
	kept = map[string]bool{}
	var did []string
	unpackAhead = func(p string, _ bool) { did = append(did, "+"+p) }
	dropAhead = func(p string) { did = append(did, "-"+p) }

	Keep([]string{"a", "b"})
	Keep([]string{"b", "c", "c"})
	KeepAlso("b")
	delete(kept, "c") // taken
	KeepAlso("c")
	Keep(nil)
	if n := len(did); n != 7 { // b and c go in any order
		t.Fatalf("did %q", did)
	}
	slices.Sort(did[5:])
	want := []string{"+a", "+b", "-a", "+c", "+c", "-b", "-c"}
	if !slices.Equal(did, want) {
		t.Errorf("did %q, want %q", did, want)
	}
}

// A recording unpacked on the thread is the same as one unpacked at once,
// is there only once, and is gone when it is dropped.
func TestUnpackedOnTheThread(t *testing.T) {
	t.Chdir("../..")
	const path = "assets/stemme/bra.mp3"
	want := LoadClip(path)
	unpackAhead(path, false)
	settled(t)
	w, _, ok := unpackedAhead(path)
	if !ok {
		t.Fatal("not unpacked")
	}
	length, onset, _ := measure(w)
	if length != want.Length || onset != want.Onset {
		t.Errorf("%v s, strikes at %v; want %v and %v", length, onset,
			want.Length, want.Onset)
	}
	if _, _, ok := unpackedAhead(path); ok {
		t.Error("taken twice")
	}
	unpackAhead(path, false)
	dropAhead(path)
	settled(t)
	if _, _, ok := unpackedAhead(path); ok {
		t.Error("there after it was dropped")
	}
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
