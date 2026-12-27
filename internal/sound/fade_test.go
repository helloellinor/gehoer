package sound

import (
	"os/exec"
	"path/filepath"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The fade itself has no jump in it, however the mixer cuts it up, and
// ends in silence. It is C, tried in C.
func TestFadeHasNoJump(t *testing.T) {
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("no C compiler")
	}
	bin := filepath.Join(t.TempDir(), "fade")
	out, err := exec.Command(cc, "-Wall", "-Werror", "-o", bin,
		"testdata/fade_test.c", "-lm").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := exec.Command(bin).CombinedOutput(); err != nil {
		t.Errorf("%v: %s", err, out)
	}
}

// fakeMixer stands in for the mixer, and writes down what it is asked.
type fakeMixer struct {
	playing map[*rl.AudioBuffer]bool
	frames  []int        // of each fade started
	done    map[int]bool // by the fade's number
	ended   []int
	room    int // how many fades there is room for
}

func useFakeMixer(t *testing.T) *fakeMixer {
	m := &fakeMixer{playing: map[*rl.AudioBuffer]bool{},
		done: map[int]bool{}, room: 10}
	was := mixer
	mixer = fader{
		playing: func(s rl.Sound) bool {
			return m.playing[s.Stream.Buffer]
		},
		stop: func(s rl.Sound) { m.playing[s.Stream.Buffer] = false },
		start: func(_ *rl.AudioBuffer, frames int) int {
			if len(m.frames) == m.room {
				return -1
			}
			m.frames = append(m.frames, frames)
			return len(m.frames) - 1
		},
		done: func(i int) bool { return m.done[i] },
		end:  func(i int) { m.ended = append(m.ended, i) },
	}
	t.Cleanup(func() { mixer, fades = was, nil })
	return m
}

// sounding is a sound that plays at 48000 a second, in the fake mixer.
func (m *fakeMixer) sounding() rl.Sound {
	s := rl.Sound{Stream: rl.AudioStream{Buffer: new(rl.AudioBuffer),
		SampleRate: 48000}}
	m.playing[s.Stream.Buffer] = true
	return s
}

// Stop lets each sounding tone fade once, also when it is called twice,
// and it is stopped only when the mixer has let it all the way down.
func TestStopFadesEachToneOnce(t *testing.T) {
	m := useFakeMixer(t)
	a, b, silent := m.sounding(), m.sounding(), m.sounding()
	m.playing[silent.Stream.Buffer] = false
	p := &Player{playing: []rl.Sound{a, b, silent}}
	p.Stop()
	p.playing = append(p.playing, a) // listed again while it fades
	p.Stop()
	if len(p.playing) != 0 || len(fades) != 2 {
		t.Fatalf("%d playing and %d fading, want 0 and 2",
			len(p.playing), len(fades))
	}
	if m.frames[0] != 2880 { // 60 ms
		t.Errorf("fades in %d frames, want 2880", m.frames[0])
	}
	settleFades()
	if !m.playing[a.Stream.Buffer] || len(fades) != 2 {
		t.Error("a tone was stopped before it had faded out")
	}
	m.done[0] = true
	settleFades()
	if m.playing[a.Stream.Buffer] || !m.playing[b.Stream.Buffer] ||
		len(fades) != 1 {
		t.Error("the tone that had faded out was not the one stopped")
	}
	m.playing[b.Stream.Buffer] = false // it came to its own end
	settleFades()
	if len(fades) != 0 || len(m.ended) != 2 {
		t.Errorf("%d still fade, %d ended", len(fades), len(m.ended))
	}
}

// A tone played again while it fades must come back, and not die away.
func TestPlayedAgainEndsTheFade(t *testing.T) {
	m := useFakeMixer(t)
	a, b := m.sounding(), m.sounding()
	fadeOut(a, fadeTime)
	fadeOut(b, fadeTime)
	endFade(a)
	if m.playing[a.Stream.Buffer] || len(m.ended) != 1 ||
		m.ended[0] != 0 || fadeOf(a) >= 0 || fadeOf(b) != 0 {
		t.Errorf("ended %v, %d fading", m.ended, len(fades))
	}
}

// A clip is let down in 5 ms, and with no room for another fade it is
// stopped all the same.
func TestClipStops(t *testing.T) {
	m := useFakeMixer(t)
	m.room = 1
	a, b := &Clip{snd: m.sounding()}, &Clip{snd: m.sounding()}
	a.Stop()
	b.Stop()
	if len(m.frames) != 1 || m.frames[0] != 240 {
		t.Errorf("fades of %v frames, want one of 240", m.frames)
	}
	if m.playing[b.snd.Stream.Buffer] {
		t.Error("the clip there was no room for plays on")
	}
}
