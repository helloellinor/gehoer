package voice

import (
	"math/rand"
	"slices"
)

// How one of a line's ways is chosen. By a throw of the dice alone, one of
// four came back at once every fourth time (as it was until 2026-12-28).

// pick chooses one of ways to say the line text: never one again before the
// others have been said, nor soon after it. have are the ways there are to
// choose among. Told for as long as the game is open, across rounds.
//
// Two lines may share words («Flott,» is praise and luck): what was said
// last is passed over in any line that has something else.
func (v *Voice) pick(text string, ways []string, have []int) int {
	i := v.choose(text, ways, have)
	v.tell(text, ways[i], i, len(have))
	return i
}

// choose is pick, with nothing said yet.
func (v *Voice) choose(text string, ways []string, have []int) int {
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
	if v.Dice != nil {
		return free[v.Dice(len(free))]
	}
	return free[rand.Intn(len(free))]
}

// tell remembers that way i of the line text, one of have, is said.
func (v *Voice) tell(text, way string, i, have int) {
	if v.said == nil {
		v.said = map[string][]int{}
	}
	said := append(v.said[text], i)
	// whole turns from long ago are forgotten
	if len(said) >= 3*have {
		said = said[have:]
	}
	v.said[text], v.last = said, ShownAs(way)
}

// without is those of from that drop does not tell of.
func without[T any](from []T, drop func(T) bool) []T {
	return slices.DeleteFunc(slices.Clone(from), drop)
}
