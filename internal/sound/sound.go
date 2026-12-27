package sound

import (
	"sync"

	"gehoer/internal/threads"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// voices is how many of one tone can sound at once. A tone played again
// starts on a voice of its own, so the one still ringing is not cut off,
// which would pop.
const voices = 4

// source is one recording (or a synthesised tone), decoded.
type source struct {
	wave  rl.Wave // until it becomes sound, on the drawing thread
	sound rl.Sound
	ready bool    // sound is loaded
	gain  float32 // the same loudness for every recording
	onset float64 // when it strikes, in seconds after it starts
}

type Player struct {
	mu sync.Mutex
	// by recording's MIDI number; a synthesised tone by minus its own
	sources map[int]*source
	tones   map[int]*[voices]rl.Sound // a source at a pitch
	next    map[int]int               // the voice each tone starts next
	playing []rl.Sound                // started since the last Stop
	run     rl.Sound                  // the last Run played, if any
}

func NewPlayer() *Player {
	// in the browser with the sound on its own thread it is started
	// before Go (web/wasm/glue.c)
	if !rl.IsAudioDeviceReady() {
		rl.InitAudioDevice()
	}
	p := &Player{
		sources: map[int]*source{},
		tones:   map[int]*[voices]rl.Sound{},
		next:    map[int]int{},
	}
	// decode every recording the game can ask for, off the drawing
	// thread, so no tone waits for its recording when it is first played
	if aheadThread {
		// in the browser: unpacked and made sound on a thread of
		// its own (ahead_tinyweb.go), each taken when first asked for
		var paths []string
		seen := map[int]bool{}
		for midi := 36; midi <= 96; midi++ {
			if key, _ := find(midi); key > 0 && !seen[key] {
				seen[key] = true
				paths = append(paths, path(key))
			}
		}
		UnpackAhead(paths, true)
		return p
	}
	threads.Start(func() {
		for midi := 36; midi <= 96; midi++ {
			key, _ := find(midi)
			p.decoded(key)
		}
	})
	return p
}

// decoded is the source with the given key, decoded now if no one has
// come to it yet. The decoding is done outside the lock, so the drawing
// thread never waits for the background.
func (p *Player) decoded(key int) *source {
	p.mu.Lock()
	s, ok := p.sources[key]
	p.mu.Unlock()
	if ok {
		return s
	}
	s = decode(key)
	p.mu.Lock()
	defer p.mu.Unlock()
	if first, ok := p.sources[key]; ok {
		rl.UnloadWave(s.wave) // the other thread came first
		return first
	}
	p.sources[key] = s
	return s
}

// toSound turns the decoded wave into sound. On the drawing thread only.
func (s *source) toSound() {
	if s.ready {
		return
	}
	s.sound = rl.LoadSoundFromWave(s.wave)
	rl.UnloadWave(s.wave)
	s.wave, s.ready = rl.Wave{}, true
}

func (p *Player) Close() {
	for len(fades) > 0 {
		endFade(fades[0].sound)
	}
	p.endRun()
	for _, vs := range p.tones {
		for _, v := range vs {
			rl.UnloadSoundAlias(v)
		}
	}
	p.mu.Lock() // the background may still be decoding
	for _, s := range p.sources {
		if s.ready {
			rl.UnloadSound(s.sound)
		} else {
			rl.UnloadWave(s.wave)
		}
	}
	p.mu.Unlock()
	rl.CloseAudioDevice()
}

// Play starts the tone with the given MIDI note number (60 = middle C).
func (p *Player) Play(midi int) { p.start(midi, 1) }

// PlaySoft starts a tone at half strength, to lie under another and not
// cover it.
func (p *Player) PlaySoft(midi int) { p.start(midi, 0.5) }

// start starts a tone at a share of its full strength.
func (p *Player) start(midi int, share float32) {
	vs := p.load(midi)
	i := p.next[midi]
	p.next[midi] = (i + 1) % voices
	key, _ := find(midi)
	rl.SetSoundVolume(vs[i], p.decoded(key).gain*share)
	play(vs[i])
	p.playing = append(p.playing, vs[i])
}

// Load readies the tone so a later Play starts at once. Decoding a
// recording takes a moment; done on the first Play it would make that tone
// late, so close behind it the next one would drown it.
func (p *Player) Load(midi int) { p.load(midi) }

func (p *Player) load(midi int) *[voices]rl.Sound {
	if vs, ok := p.tones[midi]; ok {
		return vs
	}
	key, ratio := find(midi)
	s := p.decoded(key)
	s.toSound()
	vs := new([voices]rl.Sound)
	for i := range vs {
		vs[i] = rl.LoadSoundAlias(s.sound)
		rl.SetSoundVolume(vs[i], s.gain)
		rl.SetSoundPitch(vs[i], float32(ratio))
	}
	p.tones[midi] = vs
	return vs
}

// Onset is when the tone midi strikes, in seconds after it is played.
func (p *Player) Onset(midi int) float64 {
	key, ratio := find(midi)
	return p.decoded(key).onset / ratio
}

// Stop silences everything that is sounding, in a few hundredths of a
// second (fadeTime).
func (p *Player) Stop() {
	for _, v := range p.playing {
		fadeOut(v, fadeTime)
	}
	p.playing = p.playing[:0]
}

// Update puts away what has faded out since Stop, and turns one recording
// decoded in the background into sound, so none is left to do on a first
// Play. Called once a frame.
func (p *Player) Update() {
	settleFades()
	if p.run.Stream.Buffer != nil && !mixer.playing(p.run) {
		p.endRun()
	}

	p.mu.Lock()
	var todo *source
	for _, s := range p.sources {
		if !s.ready {
			todo = s
			break
		}
	}
	p.mu.Unlock()
	if todo != nil {
		todo.toSound()
	}
}

// decode reads the recording (or makes the tone) with the given key, and
// measures its loudness and onset.
func decode(key int) *source {
	var w rl.Wave
	if key > 0 {
		// from the thread that unpacks ahead, the sound made too
		if w, s, ok := unpackedAhead(path(key)); ok &&
			s.Stream.Buffer != nil {
			_, onset, peak := measure(w)
			rl.UnloadWave(w)
			return &source{sound: s, ready: true, gain: gain(peak),
				onset: onset}
		}
		w = rl.LoadWave(path(key))
	}
	if w.FrameCount == 0 {
		w = waveOf(tone(abs(key)))
	}
	_, onset, peak := measure(w)
	return &source{wave: w, gain: gain(peak), onset: onset}
}
