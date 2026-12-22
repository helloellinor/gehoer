package main

// What the counting suggests to practise. These are rules of thumb with
// borders set by hand, and no test of anyone's ear: they point at where
// to begin.

import "sort"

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
// against each other, and how hard the shapes are. Others can read it
// as JSON (/framlegg.json).
type suggestions struct {
	Player    string       `json:"spelar"`
	Contrasts []pair       `json:"kontrast"` // to practise together
	Hardest   []difficulty `json:"vanske"`   // intervals, hardest first
	Weakest   string       `json:"svakaste"` // the weakest style, or ""
	Tones     []string     `json:"tonar"`    // names that often go wrong
}

// pair is two intervals that are mixed up, whichever was the one heard.
type pair struct {
	Low   int    `json:"spurt"` // the smaller one
	High  int    `json:"svara"`
	Name  string `json:"namn"`
	Times int    `json:"gonger"` // both ways together
}

// difficulty is how hard one interval is.
type difficulty struct {
	Shape   int     `json:"form"`
	Name    string  `json:"namn"`
	Wrong   float64 `json:"feil"`     // percent, with one decimal
	Players int     `json:"spelarar"` // how many it is judged by
}

// suggest finds them. Only intervals and tone names are looked at.
func suggest(player string, intervals *kindStats, tones []*toneStats,
	answers map[string][]answer) suggestions {
	return suggestions{
		Player:    player,
		Contrasts: contrasts(intervals.wrong),
		Hardest:   hardest(answers),
		Weakest:   weakestStyle(intervals.Shapes),
		Tones:     weakTones(tones),
	}
}

// contrasts are the pairs mixed up most. Taking a for b and b for a are
// added together, since both are helped by hearing them side by side.
func contrasts(wrong map[confusion]int) []pair {
	both := map[confusion]int{}
	for c, n := range wrong {
		low := min(c.heard, c.answered)
		high := max(c.heard, c.answered)
		both[confusion{low, high}] += n
	}
	out := []pair{} // an empty list in the JSON, and never null
	for c, n := range both {
		if n < fewestMixUps {
			continue
		}
		out = append(out, pair{
			Low:  c.heard,
			High: c.answered,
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
			if s.All < fewestAnswers {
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
	out := []difficulty{} // an empty list in the JSON, and never null
	for shape, s := range sums {
		average := s.percent / float64(s.players)
		out = append(out, difficulty{
			Shape:   shape,
			Name:    shapeName(kindInterval, shape),
			Wrong:   float64(int(average*10)) / 10,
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

// byInterval counts one player's answers for each of the intervals told
// apart by ear.
func byInterval(list []answer) map[int]*share {
	out := map[int]*share{}
	for _, a := range list {
		if a.Kind != kindInterval || a.Shape >= len(intervalNames) {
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
// "" when fewer than two have answers enough to be compared.
func weakestStyle(intervals []*shapeStats) string {
	var styles [len(styleNames)]share
	for _, s := range intervals {
		for i := range styles {
			styles[i].Right += s.Styles[i].Right
			styles[i].All += s.Styles[i].All
		}
	}
	weakest, compared := -1, 0
	for i, s := range styles {
		if s.All < fewestStyled {
			continue
		}
		compared++
		if weakest < 0 || s.Percent() < styles[weakest].Percent() {
			weakest = i
		}
	}
	if compared < 2 {
		return ""
	}
	return styleNames[weakest]
}

// weakTones are the tone names that go worst. tones has the worst first.
func weakTones(tones []*toneStats) []string {
	out := []string{} // an empty list in the JSON, and never null
	for _, t := range tones {
		if t.All() >= fewestRounds && t.Percent() < goodTone &&
			len(out) < tonesKept {
			out = append(out, t.Name)
		}
	}
	return out
}
