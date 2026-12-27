package sound

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	// fadeTime is how long Player.Stop takes to silence a tone, in
	// seconds: cut off at once, a sounding tone pops.
	fadeTime = 0.06
	// hushTime is how long Clip.Stop takes: the voice is to be gone at
	// once, only without the click of a cut.
	hushTime = 0.005
)

// fader is what a fade asks of the mixer. A value, so that a test can
// stand in for it.
type fader struct {
	playing func(rl.Sound) bool
	stop    func(rl.Sound)
	// start lets a sound down to nothing in so many frames, and gives
	// the fade's number, -1 when there is no room for more
	start func(b *rl.AudioBuffer, frames int) int
	done  func(i int) bool // nothing is left to hear of it
	end   func(i int)      // forget it; its sound must be stopped
}

// fade is a sound being let down, and its number in the mixer.
type fade struct {
	sound  rl.Sound
	number int
}

// fades are those going on, the drawing thread's alone.
var fades []fade

// fadeOf is where in fades the sound s is, -1 when it is not fading.
func fadeOf(s rl.Sound) int {
	for i, f := range fades {
		if f.sound.Stream.Buffer == s.Stream.Buffer {
			return i
		}
	}
	return -1
}

// fadeOut silences a sound in so many seconds, sample by sample in the
// mixer, so a slow frame makes no steps in it. One that is silent, or
// fading already, is left as it is.
func fadeOut(s rl.Sound, seconds float64) {
	if s.Stream.Buffer == nil || fadeOf(s) >= 0 || !mixer.playing(s) {
		return
	}
	// a sound's rate is the device's: raylib makes it so as it loads
	frames := max(1, int(seconds*float64(s.Stream.SampleRate)))
	number := mixer.start(s.Stream.Buffer, frames)
	if number < 0 {
		mixer.stop(s)
		return
	}
	fades = append(fades, fade{s, number})
}

// endFade stops a sound that is fading, to be played anew. One that is
// not fading is left alone.
func endFade(s rl.Sound) {
	i := fadeOf(s)
	if i < 0 {
		return
	}
	mixer.stop(s) // first, or it would sound at its full strength
	mixer.end(fades[i].number)
	fades = append(fades[:i], fades[i+1:]...)
}

// settleFades stops the sounds that have faded out, or come to their own
// end. Called once a frame (Player.Update).
func settleFades() {
	for i := len(fades) - 1; i >= 0; i-- {
		f := fades[i]
		if mixer.done(f.number) || !mixer.playing(f.sound) {
			endFade(f.sound)
		}
	}
}
