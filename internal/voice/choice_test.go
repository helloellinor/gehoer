package voice

import (
	"fmt"
	"slices"
	"testing"

	"gehoer/internal/localization"
)

// nWays gives n ways to say one line, and the numbers of them all.
func nWays(line string, n int) (ways []string, have []int) {
	for i := range n {
		ways = append(ways, fmt.Sprint(line, " ", i))
		have = append(have, i)
	}
	return ways, have
}

// Every way is said once before any is said again, however many there are,
// and none twice in a row, nor soon after, where one turn meets the next.
func TestNoneAgainBeforeTheOthers(t *testing.T) {
	for n := 1; n <= 20; n++ {
		v := Voice{}
		ways, have := nWays("line", n)
		var said []int
		for range 20 * n {
			said = append(said, v.pick("line", ways, have))
		}
		for turn := range slices.Chunk(said, n) {
			got := slices.Clone(turn)
			slices.Sort(got)
			if !slices.Equal(got, have) {
				t.Fatalf("%d ways: a turn was %v", n, turn)
			}
		}
		for i, way := range said {
			// the later half of a turn waits
			near := said[max(0, i-n/2):i]
			if slices.Contains(near, way) {
				t.Fatalf("%d ways: %d is in %v", n, way, near)
			}
		}
	}
}

// Which ways there are to choose among may change, as when the voice is
// turned off or the language changes: always one of them, never twice in a
// row while there is another.
func TestPickAmongFewer(t *testing.T) {
	v := Voice{}
	ways, all := nWays("line", 9)
	last := -1
	for i := range 2000 {
		have := all[i/7%4 : 9-i/5%5]
		got := v.pick("line", ways, have)
		if !slices.Contains(have, got) {
			t.Fatalf("%d is not among %v", got, have)
		}
		if got == last {
			t.Fatalf("%d twice in a row", got)
		}
		last = got
	}
}

// Two lines with some of the same words do not say them one after the
// other, as long as there is something else to say.
func TestSharedWordsNotInARow(t *testing.T) {
	v := Voice{}
	praise := []string{"Flott.", "Bra.", "Heilt rett."}
	for range 1000 {
		v.said, v.last = nil, "Flott."
		if v.pick("praise", praise, []int{0, 1, 2}) == 0 {
			t.Fatal("«Flott.» twice in a row")
		}
	}
	v.said, v.last = nil, "Flott."
	if v.pick("praise", praise, []int{0}) != 0 {
		t.Error("the only way there is was not said")
	}
}

// Bokmål rhymes in its own words, not in nynorsk's.
func TestRhymesInBokmal(t *testing.T) {
	for _, c := range [][3]string{
		{"rim vesle sekst", "Evnene er i vekst, <| liten sekst.",
			"Ørene er i vekst, <| liten sekst."},
		{"rim stor septim", "Sublim, <| stor septim.",
			"Helt legitim, <| stor septim."},
	} {
		ways := SpokenOf(c[0], nil)
		for i, want := range c[1:] {
			got := said(localization.Bokmal, c[0], ways[i])
			if got != want {
				t.Errorf("%s: %q, want %q", c[0], got, want)
			}
		}
	}
}
