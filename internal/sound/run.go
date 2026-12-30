package sound

import (
	"encoding/binary"
	"math"
	"slices"

	"gehoer/internal/threads"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Run is a row of tones that come at even steps. They are mixed into one
// sound, so that no slow frame makes them uneven.
type Run struct {
	p     *Player
	read  chan [][]float32 // from the thread that reads the recordings
	tones [][]float32
}

// NewRun reads the tones, on a thread of its own.
func (p *Player) NewRun(midis []int) *Run {
	r := &Run{p: p, read: make(chan [][]float32, 1)}
	threads.Start(func() {
		var tones [][]float32
		for _, midi := range midis {
			tones = append(tones, toneSamples(midi))
		}
		r.read <- tones
	})
	return r
}

// Play starts the run at the tone from, step seconds between the tones. It
// gives false, and is silent, when the recordings are not read yet.
func (r *Run) Play(from int, step float64) bool {
	if r.tones == nil {
		select {
		case r.tones = <-r.read:
		default:
			return false
		}
	}
	p := r.p
	p.endRun()
	w := waveOf(mix(r.tones[from:], int(math.Round(step*sampleRate))))
	defer rl.UnloadWave(w)
	p.run = rl.LoadSoundFromWave(w)
	play(p.run)
	p.playing = append(p.playing, p.run)
	return true
}

// endRun puts away the run last played.
func (p *Player) endRun() {
	if p.run.Stream.Buffer == nil {
		return
	}
	endFade(p.run)
	p.playing = slices.DeleteFunc(p.playing, func(s rl.Sound) bool {
		return s.Stream.Buffer == p.run.Stream.Buffer
	})
	rl.UnloadSound(p.run)
	p.run = rl.Sound{}
}

// toneSamples is a tone as Play sounds it: its recording at its pitch, as
// loud as every other.
func toneSamples(midi int) []float32 {
	key, ratio := find(midi)
	var w rl.Wave
	if key > 0 {
		w = rl.LoadWave(path(key))
	}
	if w.FrameCount == 0 {
		w = waveOf(tone(abs(key)))
	}
	rl.WaveFormat(&w, sampleRate, 32, 1) // it lies elsewhere after this
	defer rl.UnloadWave(w)
	loaded := rl.LoadWaveSamples(w)
	defer rl.UnloadWaveSamples(loaded)
	peak := float32(0)
	for _, v := range loaded {
		peak = max(peak, v, -v)
	}
	return repitch(loaded, ratio, gain(peak))
}

// repitch is samples played ratio times as fast, at a gain.
func repitch(samples []float32, ratio float64, gain float32) []float32 {
	if len(samples) == 0 {
		return nil
	}
	out := make([]float32, int(float64(len(samples)-1)/ratio)+1)
	for i := range out {
		at := float64(i) * ratio
		k := int(at)
		v := samples[k]
		if k+1 < len(samples) {
			v += (samples[k+1] - v) * float32(at-float64(k))
		}
		out[i] = v * gain
	}
	return out
}

// mix lays the tones over each other, each step samples after the one
// before it, whole, and gives them as 16 bit samples.
func mix(tones [][]float32, step int) []byte {
	length := 0
	for i, t := range tones {
		length = max(length, i*step+len(t))
	}
	sum := make([]float32, length)
	for i, t := range tones {
		for j, v := range t {
			sum[i*step+j] += v
		}
	}
	pcm := make([]byte, 0, 2*length)
	for _, v := range sum {
		v = max(-1, min(1, v))
		pcm = binary.LittleEndian.AppendUint16(pcm,
			uint16(int16(math.Round(float64(v)*math.MaxInt16))))
	}
	return pcm
}
