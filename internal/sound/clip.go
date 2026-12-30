package sound

import (
	"strconv"
	"time"

	"gehoer/internal/files"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Clip is a recording played whole, as it is: a line of the voice, the
// knock of a wrong answer.
type Clip struct {
	Length float64 // in seconds
	Path   string  // the recording's file; "" for one the game made
	// wave is a recording's samples, kept to find its onset by, till
	// Unload; empty for one the game made
	wave rl.Wave
	snd  rl.Sound
	// spare is snd once more, for a clip played again while the last of
	// it fades; made when first needed
	spare rl.Sound
	// for one made in code: its samples till OpenTrack has them, and
	// its number on the track
	pcm    []byte
	sample int
}

// Heard is told of every clip as it is played. For the golden trace
// (internal/game/trace_test.go), which writes down all that is heard;
// nil in the game itself, on every platform. That is why it is a variable
// here and no field of game.Platform: it is a test's ear, and nothing a
// phone or a computer gives.
var Heard func(c *Clip)

// Has tells whether there is a recording at path.
func Has(path string) bool { return files.Exists(path) }

// LoadClip loads the recording at path; nil if there is none.
func LoadClip(path string) *Clip {
	if !Has(path) {
		return nil
	}
	c := loadClip(path)
	c.Path = path
	return c
}

func loadClip(path string) *Clip {
	delete(kept, path) // taken here, ready or not
	// unpacked ahead, on a thread of its own
	if w, s, ok := unpackedAhead(path); ok {
		return recorded(w, s)
	}
	t := time.Now()
	c := recorded(rl.LoadWave(path), rl.Sound{})
	if len(loadTimes) < 16 { // nobody may be asking for them
		ms := time.Since(t).Milliseconds()
		loadTimes = append(loadTimes,
			path+" "+strconv.Itoa(int(ms))+" ms")
	}
	return c
}

// strikes are the onsets found, by recording: each takes as long to find
// as the sound takes to make, and few are asked for.
var strikes = map[string]float64{}

// Onset is when the recording strikes, in seconds after it starts.
func (c *Clip) Onset() float64 {
	at, ok := strikes[c.Path]
	if !ok && c.wave.FrameCount > 0 {
		_, at, _ = measure(c.wave)
		strikes[c.Path] = at
	}
	return at
}

// loadTimes are the recordings loadClip had to unpack itself, each with
// the time it took: every one is a wait in the frame that asked for it.
var loadTimes []string

// TakeLoadTimes gives the loadTimes since it was last asked, sixteen at
// most. The stopwatch of a measuring build writes them out
// (internal/stopwatch).
func TakeLoadTimes() []string {
	taken := loadTimes
	loadTimes = nil
	return taken
}

// ClipOf makes a clip of 16 bit mono samples.
func ClipOf(pcm []byte) *Clip {
	if madeOf != nil {
		madeOf(pcm)
	}
	c := clipOf(waveOf(pcm))
	c.pcm = pcm
	return c
}

// madeOf is shown the samples of every clip made in code, for the test
// that pins them (pinned_test.go); nil in the game.
var madeOf func(pcm []byte)

func clipOf(w rl.Wave) *Clip {
	defer rl.UnloadWave(w)
	c := recorded(w, rl.Sound{})
	c.wave = rl.Wave{} // the sound has its own copy
	return c
}

// recorded is the clip of w, a recording, which it keeps till Unload; and
// of s, the sound made of it, if it has been.
func recorded(w rl.Wave, s rl.Sound) *Clip {
	if s.Stream.Buffer == nil {
		s = rl.LoadSoundFromWave(w)
	}
	c := &Clip{snd: s, wave: w}
	if w.SampleRate > 0 {
		c.Length = float64(w.FrameCount) / float64(w.SampleRate)
	}
	return c
}

// Play starts the clip now.
func (c *Clip) Play() {
	if Heard != nil {
		Heard(c)
	}
	if fadeOf(c.snd) >= 0 {
		if c.spare.Stream.Buffer == nil {
			c.spare = rl.LoadSoundAlias(c.snd)
		}
		c.snd, c.spare = c.spare, c.snd
	}
	play(c.snd)
}

// Unload lets go of the clip's memory, unless it is still heard; it tells
// whether it did. The clip is not to be used after it.
func (c *Clip) Unload() bool {
	for _, s := range []rl.Sound{c.snd, c.spare} {
		if s.Stream.Buffer != nil &&
			(mixer.playing(s) || fadeOf(s) >= 0) {
			return false
		}
	}
	// the two have their samples in common, and one lets go of them
	if c.spare.Stream.Buffer != nil {
		rl.UnloadSoundAlias(c.spare)
	}
	if c.snd.Stream.Buffer != nil {
		rl.UnloadSound(c.snd)
	}
	rl.UnloadWave(c.wave)
	c.snd, c.spare, c.wave = rl.Sound{}, rl.Sound{}, rl.Wave{}
	return true
}

// Silenced is told of every clip that is stopped: a test's ear too, as
// Heard is.
var Silenced func(c *Clip)

// Stop stops the clip if it is playing, in a few thousandths of a second
// (hushTime).
func (c *Clip) Stop() {
	if Silenced != nil {
		Silenced(c)
	}
	fadeOut(c.snd, hushTime)
}

// measure is a wave's length and onset in seconds, and its loudest sample.
func measure(w rl.Wave) (length, onset float64, peak float32) {
	if w.SampleRate == 0 || w.FrameCount == 0 {
		return 0, 0, 0
	}
	samples := rl.LoadWaveSamples(w)
	defer rl.UnloadWaveSamples(samples)
	for _, v := range samples {
		peak = max(peak, v, -v)
	}
	rate := float64(w.SampleRate)
	return float64(w.FrameCount) / rate,
		Onset(samples, int(w.Channels), rate), peak
}

// waveOf makes a Wave of 16 bit mono samples, by way of a WAV file in
// memory.
func waveOf(pcm []byte) rl.Wave {
	f := wav(pcm)
	return rl.LoadWaveFromMemory(".wav", f, int32(len(f)))
}
