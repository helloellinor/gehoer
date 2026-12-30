package sound

import (
	"encoding/binary"
	"testing"
)

// The tones of a run come at even steps to the sample, each whole, and
// together never louder than the sound can hold.
func TestRunIsEvenAndWhole(t *testing.T) {
	const step = 100
	// each tone a click at its start and one at its end
	tone := make([]float32, 250)
	tone[0], tone[249] = 0.25, 0.125
	pcm := mix([][]float32{tone, tone, tone}, step)
	if want := 2 * (2*step + len(tone)); len(pcm) != want {
		t.Fatalf("the run is %d bytes, want %d", len(pcm), want)
	}
	want := map[int]int16{0: 8192, 100: 8192, 200: 8192,
		249: 4096, 349: 4096, 449: 4096}
	for i := range len(pcm) / 2 {
		got := int16(binary.LittleEndian.Uint16(pcm[2*i:]))
		if got != want[i] {
			t.Errorf("sample %d is %d, want %d", i, got, want[i])
		}
	}
	loud := mix([][]float32{{0.9, -0.9}, {0.9, 0.9}}, 0)
	if got := int16(binary.LittleEndian.Uint16(loud)); got != 32767 {
		t.Errorf("a sum over the top is %d, not held there", got)
	}
}

// A tone at another pitch keeps its ends, at its own loudness.
func TestRepitch(t *testing.T) {
	got := repitch([]float32{0, 1, 2, 3, 4}, 2, 0.5)
	if len(got) != 3 || got[0] != 0 || got[1] != 1 || got[2] != 2 {
		t.Errorf("an octave up: %v, want 0 1 2", got)
	}
	if len(repitch(nil, 1.5, 1)) != 0 {
		t.Error("nothing at a pitch is something")
	}
}

// The real recordings, in the loading picture's fastest run: they never
// add up to more than the sound can hold.
func TestRunDoesNotClip(t *testing.T) {
	t.Chdir("../..")
	const step = sampleRate / 10
	var sum []float32
	for i, midi := range []int{67, 69, 70, 72, 74, 75, 78, 79} {
		tone := toneSamples(midi)
		if need := i*step + len(tone); need > len(sum) {
			sum = append(sum, make([]float32, need-len(sum))...)
		}
		for j, v := range tone {
			sum[i*step+j] += v
		}
	}
	for i, v := range sum {
		if v > 1 || v < -1 {
			t.Fatalf("%.2f at %d ms", v, i*1000/sampleRate)
		}
	}
}
