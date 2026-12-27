package rhythm

import (
	"math"

	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/sound"
)

// The page's clock. All its times are in seconds of sound on the track
// (sound.Track): the bar lines, the clicks and drums, the strokes, and what
// is drawn. There are two moments to know of. What is heard now is what
// the player goes by; the picture and the strokes follow it. The mixer is
// ahead of that, by the output's delay, and nothing can be made to sound
// before it.

const (
	// putAhead is how far ahead of the mixer the clicks and drums are
	// put, in seconds: past the longest frame, and the largest piece a
	// phone mixes at a time.
	putAhead = 0.4
	// ready is how far ahead of the mixer a bar may begin at the least.
	ready = 0.05
	// pictureLead is how long after it is drawn a frame is seen, at the
	// least: the screen shows it at its next turn.
	pictureLead = 1.0 / 60
	// strokeDelayMost is how late the player's own stroke may sound. Later
	// than that it is no longer the stroke's: it pulls the hand early
	// and off the beat, and is left out (strokeSounds).
	strokeDelayMost = 0.08
)

// heard is the second of sound heard at the moment t of look.Seconds. With
// no track, in tests and pictures, it is the moment itself.
func (p *Page) heard(t float64) float64 {
	if p.Track == nil {
		return t
	}
	return p.Track.Heard(t)
}

// now is what is heard now.
func (p *Page) now() float64 { return p.heard(look.Seconds()) }

// mixed is how far the mixer has come.
func (p *Page) mixed() float64 {
	if p.Track == nil {
		return look.Seconds()
	}
	return p.Track.Mixed()
}

// put has a clip begin at second at.
func (p *Page) put(c *sound.Clip, at float64, gain float32) {
	if p.Track != nil && c != nil {
		p.Track.Put(c, at, gain)
	}
}

// look asks the platform how late the sound is heard. When that has become
// another in the middle of a bar, the bar is begun again: its strokes
// cannot be measured against what was heard before. That is not counted
// as asked for again.
func (p *Page) look() {
	if p.Track == nil {
		return
	}
	p.Track.Look(look.Seconds())
	p.lag, p.lags = p.lag+p.mixed()-p.now(), p.lags+1
	r := &p.round
	if r.jumps == p.Track.Jumps() {
		return
	}
	r.jumps = p.Track.Jumps()
	_, struck := r.firstTap()
	if r.state == rhythmPlays && !r.replay ||
		r.state == rhythmWaits && struck {
		p.playRhythm()
	}
}

// startClock begins the click in a moment, for round r.
func (p *Page) startClock(r *round) {
	if p.Track != nil {
		p.Track.Forget()
		p.Track.Look(look.Seconds())
		r.jumps = p.Track.Jumps()
	}
	r.origin = max(p.now()+0.4, p.mixed()+ready)
	r.first, r.clicks = r.origin, 0
}

// takeBack takes away the clicks and drums that have not begun, to be put
// anew by the round as it is now.
func (p *Page) takeBack() {
	if p.Track != nil {
		p.Track.Cancel()
	}
	r, mixed := &p.round, p.mixed()
	next := math.Ceil((max(mixed, r.first)-r.origin)/r.beat - 1e-6)
	r.clicks = int(next)
}

// putClicks puts the clicks of the moments to come: one every beat, as
// long as the screen is open, the first of each bar heavier. One whose
// moment is gone, as when the app slept, is left out.
func (p *Page) putClicks() {
	r, mixed := &p.round, p.mixed()
	for {
		at := r.origin + float64(r.clicks)*r.beat
		if at > mixed+putAhead {
			return
		}
		clip := p.Beat
		if opensBar(r.clicks) {
			clip = p.Downbeat
		}
		if at >= mixed {
			p.put(clip, at, 1)
		}
		r.clicks++
	}
}

// putCues puts the strokes of the bar whose moments are near.
func (p *Page) putCues() {
	r, mixed := &p.round, p.mixed()
	for i := range r.cues {
		c := &r.cues[i]
		if c.put || c.at > mixed+putAhead {
			continue
		}
		c.put = true
		if c.at >= mixed {
			p.put(handClap(c.hand), c.at, 1)
		}
	}
}

// strokeSounds sounds a stroke of the player's, at once; or, where the
// output is so slow that it would come as another beat, lets it be felt.
func (p *Page) strokeSounds(hand int) {
	if p.mixed()-p.now() > strokeDelayMost {
		p.Frame.Felt()
		return
	}
	p.put(handClap(hand), p.mixed(), 1)
}

// opensBar reports whether click n, counted from the origin, is the
// first beat of a bar: the bar line, where the click is heavier.
func opensBar(n int) bool { return n%drill.RhythmBeats == 0 }

// counting tells which beat of the count-in is heard at now, from 0, and
// how much of it is gone. ok is false outside it.
func (r *round) counting(now float64) (beat int, gone float64, ok bool) {
	b := (now-r.starts)/r.beat + drill.RhythmBeats
	if !r.counts || r.state != rhythmPlays || b < 0 ||
		b >= drill.RhythmBeats {
		return 0, 0, false
	}
	return int(b), b - math.Floor(b), true
}
