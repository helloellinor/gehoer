// Package drill is what an exercise is made of, apart from how it is
// drawn: how the questions are spaced.
package drill

// Spacing inside a blitz run (Sak 243), by ARTS: adaptive response-
// time-based sequencing (Mettler, Massey & Kellman 2011; Mettler &
// Kellman 2014, built for learning perceptual categories). Counted in
// questions, so it fits a run of a few minutes. Each interval gets a
// priority after every answer:
//
//	P = a·(N − D)·[ b·(1 − α)·ln(RT/r) + α·W ]
//
// N is the questions since it was last asked, α is 1 after a wrong
// answer, RT the thinking time of a right one. The highest priority is
// asked next. A missed interval comes back after D questions, never at
// once (its answer must leave working memory first); a right one comes
// back the later the quicker it was answered, and never for this if it was
// quicker than r: its priority stays under 0 (Learnt). When nothing has a
// priority above 0, the game picks as before (pickWeighted).
//
// The papers write «Log» without a base; ln is used here.

import "math"

// The constants of Mettler & Kellman (2014), Table 1.
const (
	artsA = 0.1 // counter weight: how fast priority grows per question
	artsB = 1.1 // default weight on the response time part
	artsR = 1.7 // response time weight, seconds
	artsW = 20  // priority increment for a wrong answer
	artsD = 2   // enforced delay, questions
)

// Spacing is the last answer to each interval in a run. The zero
// Spacing is ready to use.
type Spacing struct {
	last map[int]spaced
}

// spaced is the last answer to an interval in this run.
type spaced struct {
	at      int     // the run's answer count when it was answered
	wrong   bool    // wrong, or the clock ran out
	thought float64 // thinking time after the tones, seconds
}

// After keeps the answer to interval asked. answered is how many
// answers the run has had, this one with them.
func (s *Spacing) After(asked int, right bool, thought float64,
	answered int) {
	if s.last == nil {
		s.last = map[int]spaced{}
	}
	s.last[asked] = spaced{at: answered, wrong: !right,
		thought: thought}
}

// priority is the ARTS priority of s after answered answers.
func (s spaced) priority(answered int) float64 {
	n := float64(answered - s.at)
	if n < artsD {
		// inside the enforced delay: below 0, as the papers mean it.
		// The formula alone would turn a quick right answer (log below
		// 0) times (N − D) below 0 into a high priority
		return n - artsD
	}
	if s.wrong {
		return artsA * (n - artsD) * artsW
	}
	rt := max(s.thought, 0.05) // a log needs a time above zero
	return artsA * (n - artsD) * artsB * math.Log(rt/artsR)
}

// Due is the choice of pool (choice numbers into choices) with the
// highest priority above 0; ok false when there is none.
func (s *Spacing) Due(pool, choices []int, answered int) (int, bool) {
	best, top := 0, 0.0
	for _, c := range pool {
		a, seen := s.last[choices[c]]
		if !seen {
			continue
		}
		if p := a.priority(answered); p > top {
			best, top = c, p
		}
	}
	return best, top > 0
}

// Learnt reports whether ARTS has nothing left to bring back among
// choices: each was asked in this run, its last answer right and
// quicker than r, so its priority never rises above 0.
func (s *Spacing) Learnt(choices []int) bool {
	for _, c := range choices {
		a, seen := s.last[c]
		if !seen || a.wrong || a.thought >= artsR {
			return false
		}
	}
	return true
}

// Held reports whether interval is inside its enforced delay: asked
// less than D questions ago.
func (s *Spacing) Held(interval, answered int) bool {
	a, seen := s.last[interval]
	return seen && answered-a.at < artsD
}
