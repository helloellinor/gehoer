package voice

import (
	"fmt"
	"maps"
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
	for _, c := range [][2]string{
		{"rim vesle sekst", "Evnene er i vekst, <| liten sekst."},
		{"rim stor septim", "Sublim, <| stor septim."},
	} {
		way := SpokenOf(c[0], nil)[0]
		got := said(localization.Bokmal, c[0], way)
		if got != c[1] {
			t.Errorf("%s: %q, want %q", c[0], got, c[1])
		}
	}
}

// A favourite comes more often than any other of its line, but never twice
// running, and the others still come in turns.
func TestFavourites(t *testing.T) {
	for _, c := range []struct {
		text, lead string
		from, to   float64 // its share of the times the line is said
	}{
		{"komma Sånn, ja!", "Sånnja,", 0.40, 0.50},
		{"komma Strålande!", "Steikje bra!", 0.24, 0.34},
	} {
		v := Voice{}
		ways := SpokenOf(c.text, nil)
		var have []int
		for i := range ways {
			have = append(have, i)
		}
		const times = 4000
		said, last := map[string]int{}, ""
		for range times {
			now := lead(ways[v.pick(c.text, ways, have)])
			if now == last {
				t.Fatalf("«%s» twice running", now)
			}
			said[now]++
			last = now
		}
		share := float64(said[c.lead]) / times
		if share < c.from || share > c.to {
			t.Errorf("«%s» is %.2f of its line, want %.2f–%.2f",
				c.lead, share, c.from, c.to)
		}
		if len(said) != len(ways) {
			t.Errorf("%s: %d ways said, of %d", c.text, len(said),
				len(ways))
		}
	}
	for f := range favourites {
		if !slices.ContainsFunc(slices.Collect(maps.Values(praises)),
			func(ways []string) bool {
				return slices.Contains(ways, f)
			}) {
			t.Errorf("the favourite «%s» is no line", f)
		}
	}
}
