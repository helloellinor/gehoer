package main

// What the counting suggests to practise. These are rules of thumb with
// borders set by hand, and no test of anyone's ear: they point at where
// to begin.

import (
	"math"
	"sort"

	"gehoer/internal/drill"
)

// The borders. Below them there is too little to say anything of.
const (
	fewestMixUps  = 2  // before a pair is a contrast
	fewestAnswers = 3  // from a player, before an interval is judged
	fewestStyled  = 5  // answers, before a style is compared
	fewestRounds  = 3  // before a tone name is judged
	goodTone      = 70 // percent right: a tone name that goes well

	contrastsKept = 5
	tonesKept     = 5
)

// suggestions is what teaching can build on: what should be practised
// against each other, and how hard the shapes are. Both lists of intervals
// hold only the twelve told apart by ear (heard): of the others, a wrong
// answer tells of reading.
type suggestions struct {
	Contrasts []pair       // to practise together
	Hardest   []difficulty // intervals, hardest first
	Weakest   string       // the weakest style, or ""
	Tones     []string     // names that often go wrong
}

// pair is two intervals that are mixed up, whichever was the one heard.
type pair struct {
	Name  string // of both, the smaller one first
	Times int    // both ways together
}

// difficulty is how hard one interval is.
type difficulty struct {
	Shape   int
	Name    string
	Wrong   float64 // percent, not rounded (hardest)
	Players int     // how many it is judged by
}

// Percent is Wrong as the page shows it: a whole number, a half rounded
// upwards, as in share.Percent.
func (d difficulty) Percent() int { return int(math.Round(d.Wrong)) }

// suggest finds them. Only intervals and tone names are looked at.
func suggest(intervals *kindStats, tones []*toneStats,
	answers map[string][]answer) suggestions {
	return suggestions{
		Contrasts: contrasts(intervals.wrong),
		Hardest:   hardest(answers),
		Weakest:   weakestStyle(intervals.Shapes),
		Tones:     weakTones(tones),
	}
}

// heard tells whether an interval is one of the twelve told apart by ear,
// and no augmented or diminished one (intervalNames).
func heard(interval int) bool { return interval < drill.Heard }

// contrasts are the pairs mixed up most. Taking a for b and b for a are
// added together, since both are helped by hearing them side by side.
func contrasts(wrong map[confusion]int) []pair {
	both := map[confusion]int{}
	for c, n := range wrong {
		if !heard(c.heard) || !heard(c.answered) {
			continue
		}
		low := min(c.heard, c.answered)
		high := max(c.heard, c.answered)
		both[confusion{low, high}] += n
	}
	var out []pair
	for c, n := range both {
		if n < fewestMixUps {
			continue
		}
		out = append(out, pair{
			Name: shapeName(kindInterval, c.heard) + " – " +
				shapeName(kindInterval, c.answered),
			Times: n,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Times != out[j].Times {
			return out[i].Times > out[j].Times
		}
		return out[i].Name < out[j].Name
	})
	return out[:min(len(out), contrastsKept)]
}

// hardest is the percent wrong for each interval, the highest first. It
// is counted for each player and then averaged, so one who plays much
// weighs no more than one who plays little.
//
// It tells what was hard for those who were asked. A hard interval that
// only good players have come to can look easy.
func hardest(answers map[string][]answer) []difficulty {
	type sum struct {
		percent float64 // wrong, of all the players added
		players int
	}
	sums := map[int]*sum{}
	for _, list := range answers {
		for shape, s := range byInterval(list) {
			if !heard(shape) || s.All < fewestAnswers {
				continue
			}
			if sums[shape] == nil {
				sums[shape] = &sum{}
			}
			sums[shape].percent += 100 -
				float64(s.Right*100)/float64(s.All)
			sums[shape].players++
		}
	}
	var out []difficulty
	for shape, s := range sums {
		average := s.percent / float64(s.players)
		out = append(out, difficulty{
			Shape: shape,
			Name:  shapeName(kindInterval, shape),
			// the players are added in no fixed order, which can
			// change the last of the decimals: those are cut, so
			// that equal ones stay equal and a half is a half
			Wrong:   math.Round(average*1e6) / 1e6,
			Players: s.players,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Wrong != out[j].Wrong {
			return out[i].Wrong > out[j].Wrong
		}
		return out[i].Shape < out[j].Shape
	})
	return out
}

// byInterval counts one player's answers for each of the intervals.
func byInterval(list []answer) map[int]*share {
	out := map[int]*share{}
	for _, a := range list {
		if a.Kind != kindInterval {
			continue
		}
		if out[a.Shape] == nil {
			out[a.Shape] = &share{}
		}
		out[a.Shape].add(a.right())
	}
	return out
}

// weakestStyle is the way of playing the intervals that goes worst, or
// "" when none does: fewer than two have answers enough to be compared, or
// the two worst go equally well, by the whole percents the page shows.
func weakestStyle(intervals []*shapeStats) string {
	var styles [len(styleNames)]share
	for _, s := range intervals {
		for i := range styles {
			styles[i].Right += s.Styles[i].Right
			styles[i].All += s.Styles[i].All
		}
	}
	var compared []int // styles, the weakest first
	for i, s := range styles {
		if s.All >= fewestStyled {
			compared = append(compared, i)
		}
	}
	sort.SliceStable(compared, func(i, j int) bool {
		return styles[compared[i]].Percent() <
			styles[compared[j]].Percent()
	})
	if len(compared) < 2 || styles[compared[0]].Percent() ==
		styles[compared[1]].Percent() {
		return ""
	}
	return styleNames[compared[0]]
}

// weakTones are the tone names that go worst. tones has the worst first.
func weakTones(tones []*toneStats) []string {
	var out []string
	for _, t := range tones {
		if t.All() >= fewestRounds && t.Percent() < goodTone &&
			len(out) < tonesKept {
			out = append(out, t.Name)
		}
	}
	return out
}
