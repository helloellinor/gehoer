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
	unpackAhead = func(p string, withSound bool) {
		if withSound {
			p += " with sound"
		}
		did = append(did, "+"+p)
	}
	dropAhead = func(p string) { did = append(did, "-"+p) }

	KeepAlso("a", false)
	KeepAlso("b", true)
	KeepAlso("b", true)
	KeepOnly([]string{"b", "c"})
	KeepAlso("c", false)
	delete(kept, "c") // taken
	KeepAlso("c", false)
	KeepAlso("b", false) // now without its sound
	KeepOnly(nil)
	if n := len(did); n != 9 { // b and c go in any order
		t.Fatalf("did %q", did)
	}
	slices.Sort(did[7:])
	want := []string{"+a", "+b with sound", "-a", "+c", "+c", "-b", "+b",
		"-b", "-c"}
	if !slices.Equal(did, want) {
		t.Errorf("did %q, want %q", did, want)
	}
}
