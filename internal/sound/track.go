package sound

// Track lays short sounds in the mix at the very sample, and tells which
// sample is heard at a moment. Rytme goes by it alone: its clicks and drums
// are put there ahead, and its picture and the player's strokes are set
// against what is heard.
//
// Its time is in seconds of sound, counted by the mixer. The mixer is
// always ahead of the ear, by the output's delay: some 30 ms on a Mac's
// speakers, and 100 to 300 over Bluetooth.
//
// A nil Track is one with no sound: use it only through its owner.
type Track struct {
	out   Output
	clock clock
}

// Output is what the track asks of the mixer and the platform. A value, so
// that a test can stand in for them.
type Output struct {
	// Mixed is how far the mixer has come, in seconds of sound: nothing
	// can be put before it.
	Mixed func() float64
	// Zero tells when second 0 was heard, in seconds from now. ok is
	// false when the platform cannot tell.
	Zero func() (since float64, ok bool)
	// Put has clip c begin at second at, and Cancel takes away all that
	// has not begun.
	Put    func(c *Clip, at float64, gain float32)
	Cancel func()
}

// NewTrack is a track on out. The game's own is OpenTrack's.
func NewTrack(out Output) *Track { return &Track{out: out} }

// Look asks the platform when the sound is heard, if it is time to. Call
// it once a frame while the track is used, with the moment.
func (t *Track) Look(now float64) {
	if !t.clock.due(now) {
		return
	}
	since, ok := t.out.Zero()
	if !ok {
		since = guessedDelay - t.out.Mixed()
	}
	t.clock.take(now, now+since, ok)
}

// Forget has the track ask anew when the sound is heard, after a while in
// which it was not used. The next answer is no jump.
func (t *Track) Forget() {
	t.clock.seen, t.clock.odd = t.clock.seen[:0], t.clock.odd[:0]
	t.clock.missed = 0
}

// Heard is the second of sound heard at the moment at.
func (t *Track) Heard(at float64) float64 { return at - t.clock.zero }

// Mixed is the second of sound the mixer has come to.
func (t *Track) Mixed() float64 { return t.out.Mixed() }

// Jumps is how many times the output's delay has been found to be another,
// as when headphones are taken on: what was heard before cannot be measured
// against what comes after.
func (t *Track) Jumps() int { return t.clock.jumps }

// Known tells whether the platform tells the delay; else it is guessed.
func (t *Track) Known() bool { return t.clock.known }

// Put has c begin at second at. One that is already late begins at once,
// and one that is very late is left out.
func (t *Track) Put(c *Clip, at float64, gain float32) {
	if Heard != nil {
		Heard(c)
	}
	t.out.Put(c, at, gain)
}

// Cancel takes away all that has not begun. What is before Mixed, asked
// for after this, has begun.
func (t *Track) Cancel() { t.out.Cancel() }

// trackCalls are the functions of track.h.
type trackCalls struct {
	start  func(rate int)
	mixed  func() int64
	zero   func(rate int) (since float64, ok bool)
	sample func(pcm []byte, rate int) int
	put    func(sample int, at int64, gain float32)
	cancel func()
}

// OpenTrack hangs a track on the mixer, once, and readies clips for it:
// sounds made in code, the only ones it can play. The sound device must be
// open. It gives nil when there is none.
func OpenTrack(clips ...*Clip) *Track {
	// raylib makes every sound at the mixer's own rate
	rate := int(clips[0].snd.Stream.SampleRate)
	if rate == 0 {
		return nil
	}
	calls.start(rate)
	for _, c := range clips {
		if c.pcm != nil { // a clip of an earlier track's is there
			c.sample = calls.sample(c.pcm, sampleRate)
			c.pcm = nil
		}
	}
	return NewTrack(Output{
		Mixed: func() float64 {
			return float64(calls.mixed()) / float64(rate)
		},
		Zero: func() (float64, bool) { return calls.zero(rate) },
		Put: func(c *Clip, at float64, gain float32) {
			if c.sample >= 0 {
				frame := int64(at*float64(rate) + 0.5)
				calls.put(c.sample, frame, gain)
			}
		},
		Cancel: calls.cancel,
	})
}
