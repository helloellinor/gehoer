//go:build js

package sound

// Player plays piano tones by way of the page (clip_js.go): each tone is
// its recording at a rate, the browser sounds as many at once as are
// played, and fades them itself.
type Player struct {
	clips   map[int]*Clip // by recording's MIDI number; a synthesised tone by minus its own
	playing []int         // the page's numbers for what started since the last Stop
}

func NewPlayer() *Player {
	p := &Player{clips: map[int]*Clip{}}
	// the browser decodes every recording the game can ask for now, on a
	// thread of its own, so no tone waits for its recording when first played
	// (one at a time, web/ljod.js): the middle first, where most tones
	// lie, so the first question's are ready first
	// (queued in this order: clip, not Load, which puts one in front)
	for d := 0; d <= 24; d++ {
		p.clip(60 + d)
		if d > 0 {
			p.clip(60 - d)
		}
	}
	for midi := 85; midi <= 96; midi++ {
		p.clip(midi)
	}
	return p
}

func (p *Player) Close() {}

// Update has nothing to do: the page fades the tones.
func (p *Player) Update() {}

// Ahead is how long before its moment a sound is handed to the browser,
// which then starts it on its own sound clock, to the sample: started from
// the game's frames instead, a tone would be up to a frame late, more when
// frames are dropped.
const Ahead = 0.1

// Play starts the tone with the given MIDI note number (60 = middle C).
func (p *Player) Play(midi int) { p.PlayIn(midi, 0) }

// PlayIn starts the tone delay seconds from now, on the sound's clock.
func (p *Player) PlayIn(midi int, delay float64) {
	c, ratio := p.clip(midi)
	p.playing = append(p.playing, c.play(float32(ratio), gain(c.peak), delay))
}

// Load readies the tone so a later Play starts at once.
// A tone still waiting to be decoded is decoded next.
func (p *Player) Load(midi int) {
	c, _ := p.clip(midi)
	soundJS.Call("fram", c.name)
}

// Onset is when the tone midi strikes, in seconds after it is played.
func (p *Player) Onset(midi int) float64 {
	c, ratio := p.clip(midi)
	return c.Onset / ratio
}

// Stop silences everything that is sounding, in a few hundredths of a
// second.
func (p *Player) Stop() {
	for _, id := range p.playing {
		soundJS.Call("stogg", id, fadeTime)
	}
	p.playing = p.playing[:0]
}

// clip is the recording for the tone, and how much faster to play it.
func (p *Player) clip(midi int) (*Clip, float64) {
	key, ratio := find(midi)
	c, ok := p.clips[key]
	if !ok {
		if key > 0 {
			c = LoadClip(path(key))
		}
		if c == nil {
			c = ClipOf(tone(abs(key)))
		}
		p.clips[key] = c
	}
	return c, ratio
}
