package rhythm

import (
	"math"

	"gehoer/internal/drill"
)

// Result is how a bar was struck, measured: for finding out whether the
// output's delay is told as it should. On the phone the last ones are kept
// in a file (cmd/gehoer/results.go).
type Result struct {
	// Off is how far off the beat the strokes were, one by one, in
	// milliseconds: late is more than 0. Mean is their mean.
	Off  []int   `json:"off_ms"`
	Mean float64 `json:"mean_ms"`
	// Delay is how long after it is mixed a sound is heard, the mean
	// since the bar before: the mixer takes large steps. Told is false
	// when the platform could not tell, and it is a guess.
	Delay float64 `json:"delay_ms"`
	Told  bool    `json:"told"`

	Bpm  float64 `json:"bpm"`
	Good bool    `json:"right"`
}

// result measures the bar just judged. ok is false when it has nothing to
// tell: in Finn feilen no bar is struck, and with no sound none is heard.
func (p *Page) result() (m Result, ok bool) {
	r := &p.round
	if p.Track == nil || r.step == drill.StepCorrect {
		return m, false
	}
	start, sum := r.barStart(), 0.0
	for h := range r.hands() {
		for i, t := range r.taps[h] {
			if i < len(r.onsets[h]) {
				off := 1000 * (t - start - r.onsets[h][i]*r.beat)
				m.Off = append(m.Off, int(math.Round(off)))
				sum += off
			}
		}
	}
	tenth := func(ms float64) float64 { return math.Round(ms*10) / 10 }
	m.Mean = tenth(sum / float64(max(len(m.Off), 1)))
	m.Delay = tenth(1000 * p.lag / float64(max(p.lags, 1)))
	p.lag, p.lags = 0, 0
	m.Told, m.Good = p.Track.Known(), r.good
	m.Bpm = math.Round(60 / r.beat)
	return m, true
}
