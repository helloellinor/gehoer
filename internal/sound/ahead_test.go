package sound

import (
	"slices"
	"testing"
)

// The voice comes in two rounds, and the game asks for all of it after
// each: what came in the first is not unpacked again.
func TestUnpackAheadOnce(t *testing.T) {
	was := unpackAhead
	defer func() { unpackAhead, handed = was, map[string]bool{} }()
	handed = map[string]bool{}
	var got []string
	unpackAhead = func(path string, _ bool) { got = append(got, path) }

	UnpackAhead([]string{"a", "b"}, false)
	UnpackAhead([]string{"a", "b", "c"}, false)
	if want := []string{"a", "b", "c"}; !slices.Equal(got, want) {
		t.Errorf("handed over %q, want %q", got, want)
	}
}
