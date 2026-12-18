//go:build js

package sound

import (
	"encoding/binary"
	"fmt"
	"syscall/js"

	"gehoer/internal/files"
)

// In the browser the page plays the sound (web/ljod.js): the browser
// decodes and mixes it on a thread of its own and starts it the moment it
// is asked. raylib would mix it on the page's one thread, in blocks that
// put a tenth of a second between a tap and its tone.
var soundJS = js.Global().Get("gehoerLjod")

// Clip is a recording played whole, as it is: a line of the voice, the
// knock of a wrong answer.
type Clip struct {
	Length float64 // in seconds
	Onset  float64 // when it strikes, in seconds after it starts (Onset)
	peak   float32
	name   string // the page's name for it
	id     int    // the last time it was played, to stop
}

// measured is what the build measured of every recording (cmd/measureaudio):
// its length, onset and peak, by path. The browser decodes a recording
// only when it is first played, and these are needed before.
var measured = js.Global().Get("gehoerLjodmaal")

// Has tells whether there is a recording at path.
func Has(path string) bool { return !measured.Get(path).IsUndefined() }

// LoadClip has the page decode the recording at path; nil if there is
// none. One built into the program is handed over; the page fetches the
// others itself.
func LoadClip(path string) *Clip {
	m := measured.Get(path)
	if m.IsUndefined() {
		return nil
	}
	data := js.Null()
	if b, err := files.Read(path); err == nil {
		data = bytesJS(b)
	}
	soundJS.Call("last", path, data)
	return &Clip{Length: m.Index(0).Float(), Onset: m.Index(1).Float(), peak: float32(m.Index(2).Float()), name: path}
}

var made int

// ClipOf makes a clip of 16 bit mono samples.
func ClipOf(pcm []byte) *Clip {
	made++
	c := &Clip{name: fmt.Sprintf("laga/%d", made)}
	samples := make([]float32, len(pcm)/2)
	for i := range samples {
		v := float32(int16(binary.LittleEndian.Uint16(pcm[2*i:]))) / 32768
		samples[i] = v
		c.peak = max(c.peak, v, -v)
	}
	c.Length = float64(len(samples)) / sampleRate
	c.Onset = Onset(samples, 1, sampleRate)
	soundJS.Call("last", c.name, bytesJS(wav(pcm)))
	return c
}

func (c *Clip) Play() { c.id = c.play(1, 1, 0) }

// PlayIn starts the clip delay seconds from now, timed by the browser's
// sound clock (see Ahead).
func (c *Clip) PlayIn(delay float64) { c.id = c.play(1, 1, delay) }
func (c *Clip) Stop()                { soundJS.Call("stogg", c.id, 0) }

// play starts the clip at a rate (2 is an octave up) and a volume, delay
// seconds from now, and gives the page's number for this sounding of it.
func (c *Clip) play(rate, volume float32, delay float64) int {
	return soundJS.Call("spel", c.name, rate, volume, max(0, delay)).Int()
}

func bytesJS(b []byte) js.Value {
	a := js.Global().Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(a, b)
	return a
}
