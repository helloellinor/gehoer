package sound

import "math"

// MakeDownbeat is the click on the first beat of a rhythm bar, where
// the other beats have the button's thwock: the bar line pulls, the
// «magnet» of Melby's «Bli bedre på å lese rytme». The thwock's two
// key clicks made heavier: lower (2600 and 1500 Hz, for 3800 and
// 2400), dying a little slower, and a third louder, 0.4 of full scale.
// A weight on the one, not a bell: the beat stays one click.
func MakeDownbeat() *Clip { return clipFrom(downbeatMix(), 1) }

// downbeatMix is the downbeat's samples, at clickRate.
func downbeatMix() []float64 {
	mix := make([]float64, int(clickRate*0.05))
	keyClick(mix, 0, 2600, 8, 1100, 1)
	keyClick(mix, 220, 1500, 5, 1200, 0.3)
	m := 0.0
	for _, v := range mix {
		m = math.Max(m, math.Abs(v))
	}
	for i := range mix {
		mix[i] *= 0.4 / m
	}
	return mix
}
