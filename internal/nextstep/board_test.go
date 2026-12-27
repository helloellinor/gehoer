package nextstep

import (
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/piano"
)

// In every scale of seven tones and on every tonic, each step has its keys
// on the piano, to the right when it goes up and to the left when down.
func TestStepsLieTheirWay(t *testing.T) {
	sure := func(drill.ScaleStep) int { return 0 }
	drill.BuildShapes()
	for scale, s := range drill.Shapes[drill.KindScale] {
		if len(s.Semis) != 7 {
			continue
		}
		q := &Question{Scale: scale}
		for d := gamut.MiddleC; d <= gamut.MiddleC+4; d++ {
			q.setTonic(d)
			for _, step := range q.steps() {
				q.At, q.Down = step.Lower, step.Down
				if q.Down {
					q.At++
				}
				for range 20 { // the other key is by chance
					q.offer(sure)
					checkWay(t, s.Name, q)
				}
			}
		}
	}
}

// checkWay checks the two keys of a question on both pianos.
func checkWay(t *testing.T, name string, q *Question) {
	t.Helper()
	for _, whites := range []int{fewKeys, manyKeys} {
		b, tones := q.board(whites)
		x := map[int]float32{} // the middle of each key, by its tone
		for _, k := range b.Keys() {
			x[tones.Lo+k.Pitch] = (k.X0 + k.X1) / 2
		}
		at := q.Tones[q.At].Midi
		for _, tone := range append(q.Keys[:], q.Tones[q.Target()].Midi) {
			if tones.Shade(tone) != piano.On || x[tone] == 0 {
				t.Fatalf("%s from %d, %d keys: no key for %d",
					name, q.Tones[0].Midi, whites, tone)
			}
			if x[tone] < x[at] != q.Down {
				t.Errorf("%s from %d, %d keys: %d to %d lies "+
					"the wrong way", name, q.Tones[0].Midi,
					whites, at, tone)
			}
		}
	}
}
