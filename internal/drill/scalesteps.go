package drill

import "strconv"

// ScaleStep is one step of a scale, up or down: from a tone to its
// neighbour. Neste steg (internal/nextstep) teaches them one by one.
type ScaleStep struct {
	Scale int // its place in Shapes[KindScale]
	Lower int // the lower of the two tones: 0 is the tonic
	Down  bool
}

// Key names the step in the saved progress: "2/5/u" is harmonic minor
// from its sixth tone up to its seventh. The keys never change.
func (s ScaleStep) Key() string {
	way := "u"
	if s.Down {
		way = "d"
	}
	return strconv.Itoa(s.Scale) + "/" + strconv.Itoa(s.Lower) + "/" + way
}

// SurestStep is as sure as the player can be of a step.
const SurestStep = 3

// Sureness is how sure the player is of a step, from 0, new or missed,
// to SurestStep.
func (p *Progress) Sureness(s ScaleStep) int {
	return max(0, min(SurestStep, p.ScaleSteps[s.Key()]))
}

// GradeStep remembers an answer to a step: a right one makes it surer by
// one, and a miss takes it down to 1 or, from there, to 0.
func (p *Progress) GradeStep(s ScaleStep, right bool) {
	n := p.Sureness(s)
	if right {
		n = min(SurestStep, n+1)
	} else {
		n = max(0, min(1, n-1))
	}
	if p.ScaleSteps == nil {
		p.ScaleSteps = map[string]int{}
	}
	p.ScaleSteps[s.Key()] = n
	p.Save()
}
