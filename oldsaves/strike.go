package rhythm

import (
	"gehoer/internal/drill"
	"gehoer/internal/look"
)

// Strike answers the bar asked, right or wrong, as the pads and the keys
// do, and judges it. It gives the moment the last stroke is let go.
func (p *Page) Strike(right bool) (end float64) {
	r := &p.round
	end = max(look.Seconds(), r.at)
	if r.step == drill.StepCorrect {
		r.chosen = r.changed
		if !right {
			r.chosen = (r.changed + 1) % len(r.bars[drill.HandR])
		}
	} else {
		for h := 0; h < r.hands(); h++ {
			for i, on := range r.onsets[h] {
				down := r.at + on*r.beat
				up := down + r.durs[h][i]*r.beat
				r.taps[h] = append(r.taps[h], down)
				r.lifts[h] = append(r.lifts[h], up)
				end = max(end, up)
			}
		}
		if !right { // a stroke too many
			r.taps[0] = append(r.taps[0], end)
			r.lifts[0] = append(r.lifts[0], end)
		}
	}
	p.judgeRhythm()
	return end
}

// Tempo chooses the tempo of the lesson open.
func (p *Page) Tempo(bpm float64) { p.setTempo(bpm) }
