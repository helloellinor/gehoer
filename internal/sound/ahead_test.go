package sound

import (
	"slices"
	"testing"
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
