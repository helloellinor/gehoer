package sound

import (
	"encoding/binary"
	"math"
	"testing"
)

// The sounds the game makes in code. Nothing is played here: the tests
// look at the samples, or at a Clip's length, and open no sound device.
//
// The noise in them is new every time (math/rand), so no two clicks have
// the same samples. The tests ask for what holds for all of them: how
// long the sound is, how loud, and that it ends quietly.

func peakOf(samples []float64) float64 {
	peak := 0.0
	for _, v := range samples {
		peak = max(peak, math.Abs(v))
	}
	return peak
}

// Each sound is as long as it was made to be, loud enough to be heard,
// and has died away at its end: one cut off while it still sounds ends
// with a pop.
func TestMadeSamples(t *testing.T) {
	for _, s := range []struct {
		name    string
		samples []float64
		length  int     // in samples, 44 100 a second
		lo, hi  float64 // its peak lies between these
	}{
		{"dry knock", clickDry(), 2646, 0.2, 0.9}, // 60 ms
		{"thump", clickBody(), 7056, 0.2, 0.5},    // 160 ms
		{"pop", popSamples(), 6174, 0.3, 1.05},    // 140 ms
		{"twinkle", twinkleSamples(), 22050, 0.3, 1.5},
		// made to be exactly 0.4 of full scale
		{"downbeat", downbeatMix(), 2205, 0.3999, 0.4001},
	} {
		if len(s.samples) != s.length {
			t.Errorf("%s: %d samples, want %d",
				s.name, len(s.samples), s.length)
		}
		peak := peakOf(s.samples)
		if peak < s.lo || peak > s.hi {
			t.Errorf("%s: peak %.4f, want %v to %v",
				s.name, peak, s.lo, s.hi)
		}
		end := s.samples[len(s.samples)-44:] // the last millisecond
		if left := peakOf(end) / peak; left > 0.05 {
			t.Errorf("%s: ends at %.0f %% of its peak",
				s.name, 100*left)
		}
	}
}

// The clips the game plays last as long as their comments say, so a sound
// is over before the next is due.
func TestMadeClipLengths(t *testing.T) {
	for _, c := range []struct {
		name string
		clip *Clip
		want float64 // seconds
	}{
		{"click", MakeClick(), 0.16},
		{"pop", MakePop(), 0.14},
		{"twinkle", MakeTwinkle(), 0.5},
		{"clap", Clap(), 0.25},
		{"clave", Clave(), 0.12},
		{"downbeat", MakeDownbeat(), 0.05},
		{"thwock", MakeThwock(), 0.04},
	} {
		if math.Abs(c.clip.Length-c.want) > 0.0001 {
			t.Errorf("%s lasts %.4f s, want %v",
				c.name, c.clip.Length, c.want)
		}
	}
}

// The clap and the claves are made once and kept: they are asked for at
// every stroke of the rhythm.
func TestClapMadeOnce(t *testing.T) {
	clap, clave := Clap(), Clave()
	if Clap() != clap || Clave() != clave {
		t.Error("a new clip was made for a stroke")
	}
}

// keyClick adds its burst from sample at on, and leaves what is before it
// alone: the clap's three hands must come one after another.
func TestKeyClickStartsWhereAsked(t *testing.T) {
	out := make([]float64, 1000)
	keyClick(out, 400, 1100, 4, 420, 1)
	if early := peakOf(out[:400]); early != 0 {
		t.Errorf("sound before its start: %v", early)
	}
	if peakOf(out[400:]) == 0 {
		t.Error("no sound after its start")
	}
}

// samplesOf reads 16 bit samples, as a WAV file holds them.
func samplesOf(pcm []byte) []int {
	out := make([]int, len(pcm)/2)
	for i := range out {
		out[i] = int(int16(binary.LittleEndian.Uint16(pcm[2*i:])))
	}
	return out
}

// The tone used where a recording is missing starts and ends in silence,
// so it does not pop, and has the pitch of its number: 69 is the A of the
// tuning fork, which swings 440 times a second.
func TestSynthesisedTone(t *testing.T) {
	s := samplesOf(tone(69))
	if len(s) != 2*44100 {
		t.Fatalf("%d samples, want two seconds", len(s))
	}
	if s[0] != 0 {
		t.Errorf("starts at %d, want 0", s[0])
	}
	if last := s[len(s)-1]; last < -50 || last > 50 {
		t.Errorf("ends at %d, want near 0", last)
	}
	// swings in half a second, late in the tone, when the overtones
	// have mostly died away and only the tone itself is left
	swings := 0
	for i := 44100; i < 44100+22050; i++ {
		if s[i-1] < 0 && s[i] >= 0 {
			swings++
		}
	}
	if swings < 219 || swings > 221 {
		t.Errorf("%d swings in half a second, want 220", swings)
	}
}

// No synthesised tone crackles. A sample too large for 16 bits wraps round
// to the other side, a jump of nearly the whole range, 65 536. The tone's
// own swings are far smaller from one sample to the next: at most 18 500,
// in the highest tone the game plays. And all the tones are equally
// strong as they are played, with the gain a source gets by its peak.
func TestSynthesisedTonesDoNotCrackle(t *testing.T) {
	const limit = 20000
	weakest, strongest := math.Inf(1), 0.0
	for midi := 36; midi <= 96; midi++ { // all the game plays
		s := samplesOf(tone(midi))
		peak, jumps, power := 0, 0, 0.0
		for i, v := range s {
			peak = max(peak, abs(v))
			power += float64(v) * float64(v)
			if i > 0 && abs(v-s[i-1]) > limit {
				jumps++
			}
		}
		if jumps > 0 {
			t.Errorf("tone %d: %d jumps of more than %d",
				midi, jumps, limit)
		}
		// half of full scale at least: a faint tone would be coarse
		if peak < 16384 || peak >= 32767 {
			t.Errorf("tone %d: peak %d, want 16384 to 32766",
				midi, peak)
		}
		played := math.Sqrt(power/float64(len(s))) *
			float64(gain(float32(peak)/32768))
		weakest = min(weakest, played)
		strongest = max(strongest, played)
	}
	// 3 % is a quarter of a decibel, less than the ear can tell
	if strongest > 1.03*weakest {
		t.Errorf("the strongest tone is %.3f times the weakest",
			strongest/weakest)
	}
}

// wav puts the header of a WAV file before the samples. The places and
// the values are the file format's, not ours: a player that finds another
// number there plays noise, or nothing.
func TestWavHeader(t *testing.T) {
	pcm := []byte{1, 2, 3, 4, 5, 6} // three samples
	f := wav(pcm)
	if len(f) != 50 {
		t.Fatalf("%d bytes, want 44 of header and 6 of sound", len(f))
	}
	for at, want := range map[int]string{0: "RIFF", 8: "WAVE",
		12: "fmt ", 36: "data", 44: string(pcm)} {
		if got := string(f[at : at+len(want)]); got != want {
			t.Errorf("byte %d: %q, want %q", at, got, want)
		}
	}
	u16, u32 := binary.LittleEndian.Uint16, binary.LittleEndian.Uint32
	for _, n := range []struct {
		what      string
		got, want uint32
	}{
		{"bytes after this number", u32(f[4:]), 42},
		{"size of the format part", u32(f[16:]), 16},
		{"format (1 is plain samples)", uint32(u16(f[20:])), 1},
		{"channels", uint32(u16(f[22:])), 1},
		{"samples a second", u32(f[24:]), 44100},
		{"bytes a second", u32(f[28:]), 88200},
		{"bytes a sample", uint32(u16(f[32:])), 2},
		{"bits a sample", uint32(u16(f[34:])), 16},
		{"bytes of sound", u32(f[40:]), 6},
	} {
		if n.got != n.want {
			t.Errorf("%s: %d, want %d", n.what, n.got, n.want)
		}
	}
}

// Every recording is played equally loud, however loud it was recorded.
// One of silence must not be turned up without end.
func TestGainEvensOutLoudness(t *testing.T) {
	quiet, loud := 0.1*gain(0.1), 0.9*gain(0.9)
	if math.Abs(float64(quiet-loud)) > 1e-6 {
		t.Errorf("a quiet recording plays at %v, a loud at %v",
			quiet, loud)
	}
	if g := float64(gain(0)); math.IsInf(g, 0) || math.IsNaN(g) {
		t.Errorf("silence is played at %v", g)
	}
}

// Onset is where the ear hears the beat. A low tone after silence is
// heard where it starts; a hiss before it, as the s of a word, is not the
// beat. The answer comes in steps of a hundredth of a second.
func TestOnset(t *testing.T) {
	const rate = 44100
	s := make([]float32, rate) // one second
	fill := func(from, to, pitch float64) {
		for i := int(from * rate); i < int(to*rate); i++ {
			at := float64(i) / rate
			s[i] = float32(0.5 * math.Sin(2*math.Pi*pitch*at))
		}
	}
	fill(0.3, 1, 220)
	if got := Onset(s, 1, rate); math.Abs(got-0.3) > 0.02 {
		t.Errorf("a tone from 0.3 s strikes at %v", got)
	}
	fill(0.1, 0.3, 9000) // the hiss
	if got := Onset(s, 1, rate); math.Abs(got-0.3) > 0.02 {
		t.Errorf("with a hiss before it, it strikes at %v", got)
	}
	if got := Onset(nil, 1, rate); got != 0 {
		t.Errorf("no sound at all strikes at %v, want 0", got)
	}
}

// Stop lets each sounding tone fade once, also when it is called twice. A
// tone played again while it fades must come back, not die away.
func TestStopFadesEachToneOnce(t *testing.T) {
	a, b := &voice{gain: 0.5}, &voice{gain: 0.4}
	p := &Player{playing: []*voice{a, b}}
	p.Stop()
	p.playing = append(p.playing, a) // listed again while it fades
	p.Stop()
	if len(p.playing) != 0 || len(p.fading) != 2 {
		t.Fatalf("%d playing and %d fading, want 0 and 2",
			len(p.playing), len(p.fading))
	}
	p.unfade(a)
	if a.fade != 0 || len(p.fading) != 1 || p.fading[0] != b {
		t.Errorf("a tone played again still fades: %d fading",
			len(p.fading))
	}
}
