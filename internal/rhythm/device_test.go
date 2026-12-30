package rhythm

import (
	"math"
	"math/rand"

	"gehoer/internal/sound"
)

// device is a phone or computer that makes no sound: it mixes in pieces,
// what is mixed is heard after a delay, and it keeps what it is given.
type device struct {
	piece float64 // seconds mixed at a time
	delay float64 // from mixed till heard, at the least
	fast  float64 // how much faster its clock runs than the game's
	noise float64 // how far off its answers are, at the most
	mute  int     // so many times to come it cannot tell

	now  func() float64
	puts []strike
}

// strike is a sound on the track.
type strike struct {
	clip *sound.Clip
	at   float64
}

func (d *device) mixed() float64 {
	return math.Ceil(d.now()*(1+d.fast)/d.piece) * d.piece
}

// heardAt is the moment second s of the track is heard, in truth.
func (d *device) heardAt(s float64) float64 {
	return (s + d.delay) / (1 + d.fast)
}

func (d *device) track() *sound.Track {
	return sound.NewTrack(sound.Output{
		Mixed: d.mixed,
		Zero: func() (float64, bool) {
			if d.mute > 0 {
				d.mute--
				return 0, false
			}
			off := 0.0
			if d.noise > 0 {
				off = (rand.Float64()*2 - 1) * d.noise
			}
			return off + d.delay - d.now()*(1+d.fast), true
		},
		Put: func(c *sound.Clip, at float64, _ float32) {
			// what is late begins with the next piece
			d.puts = append(d.puts,
				strike{c, max(at, d.mixed())})
		},
		Cancel: func() {
			mixed, kept := d.mixed(), d.puts[:0]
			for _, p := range d.puts {
				if p.at < mixed {
					kept = append(kept, p)
				}
			}
			d.puts = kept
		},
	})
}
