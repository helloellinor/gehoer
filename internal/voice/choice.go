package voice

import (
	"math/rand"
	"slices"
	"strings"
)

// How one of a line's ways is chosen. By a throw of the dice alone, one of
// four came back at once every fourth time (as it was until 2026-12-28).

// pick chooses one of ways to say the line text: never one again before the
// others have been said, nor soon after it. have are the ways there are to
// choose among. Told for as long as the game is open, across rounds.
// Favourites come more often than the others, outside their turns.
//
// Two lines may share words («Flott,» is praise and luck): what was said
// last is passed over in any line that has something else.
func (v *Voice) pick(text string, ways []string, have []int) int {
	if v.said == nil {
		v.said = map[string][]int{}
	}
	if i := v.favourite(text, ways, have); i >= 0 {
		v.lastFavourite[text], v.last = true, ShownAs(ways[i])
		return i
	}
	delete(v.lastFavourite, text)
	if other := without(have, func(i int) bool {
		return favourites[lead(ways[i])] > 0
	}); len(other) > 0 {
		have = other
	}
	// the ways said, the last one last
	said := slices.DeleteFunc(v.said[text], func(i int) bool {
		return !slices.Contains(have, i)
	})
	// what is said in this turn, when all have been said a new one begins
	turn := said[len(said)-len(said)%len(have):]
	// of the turn before, the later half waits a little longer
	late := said[max(0, len(said)-len(have)/2):]
	free := without(have, func(i int) bool {
		return slices.Contains(turn, i) || slices.Contains(late, i)
	})
	if other := without(free, func(i int) bool {
		return ShownAs(ways[i]) == v.last
	}); len(other) > 0 {
		free = other
	}
	i := free[rand.Intn(len(free))]
	said = append(said, i)
	// whole turns from long ago are forgotten
	if len(said) >= 3*len(have) {
		said = said[len(have):]
	}
	v.said[text], v.last = said, ShownAs(ways[i])
	return i
}

// favourite is the way of the line text that is a favourite, when it is
// to be said now; -1 when another is.
func (v *Voice) favourite(text string, ways []string, have []int) int {
	if v.lastFavourite == nil {
		v.lastFavourite = map[string]bool{}
	}
	if v.lastFavourite[text] {
		return -1
	}
	for _, i := range have {
		chances := favourites[lead(ways[i])]
		if chances > 0 && ShownAs(ways[i]) != v.last &&
			rand.Intn(10) < chances {
			return i
		}
	}
	return -1
}

// lead is what is kept of way, praise that leads into a name.
func lead(way string) string {
	before, _, _ := strings.Cut(way, " <| ")
	return before
}

// without is those of from that drop does not tell of.
func without(from []int, drop func(int) bool) []int {
	return slices.DeleteFunc(slices.Clone(from), drop)
}
