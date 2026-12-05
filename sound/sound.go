// Package sound plays piano tones: recordings of a grand piano (Salamander
// Grand Piano by Alexander Holm, CC BY 3.0, in assets/piano), one for every
// third semitone, tuned to the tones between. Without them it synthesises a
// simple piano-like tone.
package sound

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	sampleRate = 44100
	seconds    = 2.0
)

type Player struct {
	cache map[int]rl.Sound
}

func NewPlayer() *Player {
	rl.InitAudioDevice()
	return &Player{cache: make(map[int]rl.Sound)}
}

func (p *Player) Close() {
	for _, s := range p.cache {
		rl.UnloadSound(s)
	}
	rl.CloseAudioDevice()
}

// Play starts the tone with the given MIDI note number (60 = middle C).
func (p *Player) Play(midi int) {
	rl.PlaySound(p.Load(midi))
}

// Load readies the tone so a later Play starts at once. Decoding and tuning
// a recording takes a moment; done on the first Play it would make that
// tone late, so close behind it the next one would drown it.
func (p *Player) Load(midi int) rl.Sound {
	s, ok := p.cache[midi]
	if !ok {
		w, ok := sampled(midi)
		if !ok {
			w = tone(midi)
		}
		s = rl.LoadSoundFromWave(w)
		p.cache[midi] = s
	}
	return s
}

// Stop silences everything that is sounding.
func (p *Player) Stop() {
	for _, s := range p.cache {
		rl.StopSound(s)
	}
}

// tone builds a decaying tone from a few harmonics, 16 bit mono.
func tone(midi int) rl.Wave {
	freq := 440 * math.Pow(2, float64(midi-69)/12)
	harmonics := []float64{1, 0.45, 0.25, 0.12, 0.06, 0.03}
	n := int(sampleRate * seconds)
	data := make([]byte, n*2)
	for i := 0; i < n; i++ {
		t := float64(i) / sampleRate
		v := 0.0
		for h, amp := range harmonics {
			k := float64(h + 1)
			// higher harmonics die away faster, as on a struck string
			v += amp * math.Exp(-t*(1.6+0.9*k)) * math.Sin(2*math.Pi*freq*k*t)
		}
		attack := math.Min(1, t/0.008)
		release := math.Min(1, (seconds-t)/0.08)
		// 0.11 keeps a four-note chord below full scale
		v *= 0.11 * attack * release
		binary.LittleEndian.PutUint16(data[i*2:], uint16(int16(v*32767)))
	}
	return rl.NewWave(uint32(n), sampleRate, 16, 1, data)
}

// sampleDir holds the recordings, named by MIDI number: 24.mp3, 27.mp3 ...
const sampleDir = "assets/piano"

// sampled tunes the nearest recording to the tone: played faster for a
// higher tone, slower for a lower one, at most a semitone and a half away.
func sampled(midi int) (rl.Wave, bool) {
	for d := 0; d <= 2; d++ {
		for _, src := range []int{midi - d, midi + d} {
			path := fmt.Sprintf("%s/%d.mp3", sampleDir, src)
			if _, err := os.Stat(path); err != nil {
				continue
			}
			w := rl.LoadWave(path)
			if w.FrameCount == 0 {
				continue
			}
			in := rl.LoadWaveSamples(w)
			ch := int(w.Channels)
			rate := float64(w.SampleRate)
			rl.UnloadWave(w)
			return tuned(in, ch, rate, math.Pow(2, float64(midi-src)/12)), true
		}
	}
	return rl.Wave{}, false
}

// tuned reads the samples ratio times faster, as 16 bit mono at sampleRate.
func tuned(in []float32, ch int, rate, ratio float64) rl.Wave {
	frames := len(in) / ch
	step := ratio * rate / sampleRate
	n := int(float64(frames-1) / step)
	peak := float32(0)
	for _, v := range in {
		peak = max(peak, v, -v)
	}
	// the same loudness for every tone, low enough for a four-note chord
	gain := 0.3 / math.Max(float64(peak), 1e-6)
	data := make([]byte, n*2)
	for i := 0; i < n; i++ {
		pos := float64(i) * step
		j := int(pos)
		f := pos - float64(j)
		a, b := float64(in[j*ch]), float64(in[min(j+1, frames-1)*ch])
		v := (a + (b-a)*f) * gain
		binary.LittleEndian.PutUint16(data[i*2:], uint16(int16(math.Max(-1, math.Min(1, v))*32767)))
	}
	return rl.NewWave(uint32(n), sampleRate, 16, 1, data)
}
