package piano

import (
	"testing"

	"gehoer/internal/localization"
)

// The letters typed fill the names that begin with them, and no others.
func TestTypedOf(t *testing.T) {
	for _, c := range []struct {
		name, typed string
		want        int
	}{
		{"fiss", "", 0}, {"fiss", "f", 1}, {"fiss", "FI", 2},
		{"fiss", "fiss", 4}, {"fiss", "e", 0}, {"f", "fi", 0},
	} {
		if got := typedOf(c.name, c.typed); got != c.want {
			t.Errorf("%q typed of %s: %d letters, want %d", c.typed,
				c.name, got, c.want)
		}
	}
}

// A name is written with a capital, and asking again costs nothing.
func TestWritten(t *testing.T) {
	var n Names
	if got := n.Written("fiss", localization.Nynorsk); got != "Fiss" {
		t.Errorf("fiss is written %q", got)
	}
	again := testing.AllocsPerRun(10, func() {
		n.Written("fiss", localization.Nynorsk)
	})
	if again != 0 {
		t.Errorf("%v allocations to ask again", again)
	}
}

// The black keys here are those of the model.
func TestIsBlack(t *testing.T) {
	for _, k := range OctaveKeys[2] {
		if isBlack(k.Pitch%12) != k.Black {
			t.Errorf("key %d: black is %v", k.Pitch, !k.Black)
		}
	}
}
