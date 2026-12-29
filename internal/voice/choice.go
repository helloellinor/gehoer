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
// choose among, one at least. Told for as long as the game is open, across
// rounds. Favourites come more often than the others, outside their turns.
//
// Two lines may share words («Flott,» is praise and luck): what was said
// last is passed over in any line that has something else.
func (v *Voice) pick(text string, ways []string, have []int) int {
	i := v.choose(text, ways, have)
	v.tell(text, ways, i, have)
	return i
}

// choose is pick, with nothing said yet.
func (v *Voice) choose(text string, ways []string, have []int) int {
	if i := v.favourite(ways, have); i >= 0 {
		return i
	}
	have = ordinary(ways, have)
	// the ways said, the last one last
	said := without(v.said[text], func(i int) bool {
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
	return free[v.throw(len(free))]
}

// throw is a number from 0 up to n, by the dice.
func (v *Voice) throw(n int) int {
	if v.Dice != nil {
		return v.Dice(n)
	}
	return rand.Intn(n)
}

// tell remembers that way i of the line text, one of have, is said.
func (v *Voice) tell(text string, ways []string, i int, have []int) {
	if v.said == nil {
		v.said = map[string][]int{}
	}
	v.last = ShownAs(ways[i])
	if strings.Contains(ways[i], " <| ") {
		v.lastPraise = lead(ways[i])
		// a favourite may be due now that was not when the lines
		// with one were chosen ahead (Ready)
		for next := range v.next {
			word := strings.TrimPrefix(next, "komma ")
			if slices.ContainsFunc(praises[word],
				func(way string) bool {
					return favourites[way] > 0
				}) {
				delete(v.next, next)
			}
		}
	}
	if favourites[lead(ways[i])] > 0 {
		return // it has no turn
	}
	said, n := append(v.said[text], i), len(ordinary(ways, have))
	// whole turns from long ago are forgotten
	if len(said) >= 3*n {
		said = said[n:]
	}
	v.said[text] = said
}

// favourite is the way of the line text that is a favourite, when it is
// to be said now; -1 when another is.
func (v *Voice) favourite(ways []string, have []int) int {
	for _, i := range have {
		chances := favourites[lead(ways[i])]
		if chances > 0 && lead(ways[i]) != v.lastPraise &&
			v.throw(10) < chances {
			return i
		}
	}
	return -1
}

// ordinary is those of have that are no favourites; all, if none is left.
func ordinary(ways []string, have []int) []int {
	other := without(have, func(i int) bool {
		return favourites[lead(ways[i])] > 0
	})
	if len(other) == 0 {
		return have
	}
	return other
}

// lead is what is kept of way, praise that leads into a name.
func lead(way string) string {
	before, _, _ := strings.Cut(way, " <| ")
	return before
}

// without is those of from that drop does not tell of.
func without[T any](from []T, drop func(T) bool) []T {
	return slices.DeleteFunc(slices.Clone(from), drop)
}
