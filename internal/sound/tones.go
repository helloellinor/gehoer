// Package sound plays piano tones: recordings of a grand piano (Salamander
// Grand Piano by Alexander Holm, CC BY 3.0, in assets/piano), one for every
// third semitone, tuned to the tones between as they play. Without them it
// synthesises a simple piano-like tone. It also plays recordings whole, as
// they are (Clip): the lines of the voice, the knock of a wrong answer.
//
// raylib plays the sound (sound.go, clip.go).
package sound

import (
	"encoding/binary"
	"fmt"
	"math"
	"sync"
)

const (
	// sampleRate is how many samples a second there are in every sound
	// made in code, the tones here and the clicks (click.go): wav writes
	// it at the head of them all.
	sampleRate = 44100
	// seconds is how long a synthesised tone lasts.
	seconds = 2.0
	// fadeTime is how long Stop takes to silence a tone: cut off at once,
	// a sounding tone pops.
	fadeTime = 0.06
)

// gain is how loud to play a recording whose loudest sample is peak: the
// same loudness for every recording, low enough for a four-note chord.
func gain(peak float32) float32 {
	return float32(0.3 / math.Max(float64(peak), 1e-6))
}

// sampleDir holds the recordings, named by MIDI number: 24.mp3, 27.mp3 ...
const sampleDir = "assets/piano"

var (
	foundMu sync.Mutex
	found   = map[int][2]float64{}
)

// find is the recording nearest the tone, at most two semitones away, and
// how much faster to play it to tune it to the tone. Without one, the key
// is minus the tone: a synthesised tone, played as it is.
func find(midi int) (key int, ratio float64) {
	foundMu.Lock()
	defer foundMu.Unlock()
	if f, ok := found[midi]; ok {
		return int(f[0]), f[1]
	}
	key, ratio = -midi, 1
search:
	for d := 0; d <= 2; d++ {
		for _, src := range []int{midi - d, midi + d} {
			if Has(path(src)) {
				key, ratio = src, math.Pow(2, float64(midi-src)/12)
				break search
			}
		}
	}
	found[midi] = [2]float64{float64(key), ratio}
	return key, ratio
}

func path(midi int) string { return fmt.Sprintf("%s/%d.mp3", sampleDir, midi) }

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// tone builds a decaying tone from a few harmonics, 16 bit mono.
//
// The whole tone is divided by what the harmonics come to together. So
// it stays within full scale even if all were at their peak at once: a
// sample past it would wrap round to the other side, a crackle. Every
// tone is divided by the same, so all are equally strong. How loud it is
// played is decided by gain, as for a recording.
func tone(midi int) []byte {
	freq := 440 * math.Pow(2, float64(midi-69)/12)
	harmonics := []float64{1, 0.45, 0.25, 0.12, 0.06, 0.03}
	total := 0.0
	for _, amp := range harmonics {
		total += amp
	}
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
		v *= attack * release / total
		binary.LittleEndian.PutUint16(data[i*2:], uint16(int16(v*32767)))
	}
	return data
}

// wav is a WAV file of 16 bit mono samples, which raylib and the browser
// both read.
func wav(data []byte) []byte {
	h := make([]byte, 44, 44+len(data))
	copy(h, "RIFF")
	binary.LittleEndian.PutUint32(h[4:], uint32(36+len(data)))
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1) // PCM
	binary.LittleEndian.PutUint16(h[22:], 1) // mono
	binary.LittleEndian.PutUint32(h[24:], sampleRate)
	binary.LittleEndian.PutUint32(h[28:], sampleRate*2)
	binary.LittleEndian.PutUint16(h[32:], 2)
	binary.LittleEndian.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], uint32(len(data)))
	return append(h, data...)
}
