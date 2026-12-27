package drill

import (
	"cmp"
	"strconv"
)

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
	// always after the answer before it, also when the clock is set back
	// or another device's was ahead
	key := s.Key()
	p.setStep(key, n, max(Now().UnixMilli(), p.ScaleStepsAt[key]+1))
	p.Save()
}

// setStep keeps how sure the player is of the step with a key, and when it
// was practised; 0 for not known.
func (p *Progress) setStep(key string, sureness int, at int64) {
	if p.ScaleSteps == nil {
		p.ScaleSteps = map[string]int{}
	}
	p.ScaleSteps[key] = sureness
	if at == 0 {
		return
	}
	if p.ScaleStepsAt == nil {
		p.ScaleStepsAt = map[string]int64{}
	}
	p.ScaleStepsAt[key] = at
}

// JoinScaleSteps takes in the steps practised with another game or on
// another device: of each step the one practised last, as with the cards.
// The highest would not do, since a miss lowers it. One without a time
// gives way to one that has; of two with the same time, or none, the
// surest stays. So the order they are joined in never matters, nor how
// many times.
func (p *Progress) JoinScaleSteps(other *Progress) {
	for key, n := range other.ScaleSteps {
		if !p.hasStep(key, other) {
			p.setStep(key, n, other.ScaleStepsAt[key])
		}
	}
}

// HasScaleSteps reports whether joining the other's steps would change
// nothing.
func (p *Progress) HasScaleSteps(other *Progress) bool {
	for key := range other.ScaleSteps {
		if !p.hasStep(key, other) {
			return false
		}
	}
	return true
}

// hasStep reports whether p's step stands before the other's.
func (p *Progress) hasStep(key string, other *Progress) bool {
	ours, met := p.ScaleSteps[key]
	return met && cmp.Or(
		cmp.Compare(p.ScaleStepsAt[key], other.ScaleStepsAt[key]),
		cmp.Compare(ours, other.ScaleSteps[key]),
	) >= 0
}
