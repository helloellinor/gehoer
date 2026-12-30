package splash

import (
	"math"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// heard is what a loading picture has played: each tone, and when.
type heard struct {
	midi []int
	at   []float64
}

// climbing is a loading picture with all its parts ready, that writes
// down what it plays. With mixed, the run to the top is one sound.
func climbing(now *float64, h *heard, mixed bool) *Screen {
	part := introPart{tex: rl.Texture2D{ID: 1}}
	l := &Screen{w: 1, staff: part, clef: part, name: part}
	for i := range l.notes {
		l.notes[i] = part
	}
	l.play = func(midi int) {
		h.midi = append(h.midi, midi)
		h.at = append(h.at, *now)
	}
	l.run = func(from int) bool {
		for i, n := range introNotes[from:] {
			if !mixed {
				return false
			}
			h.midi = append(h.midi, n.midi)
			h.at = append(h.at, *now+float64(i)*RunStep)
		}
		return mixed
	}
	return l
}

// However the loading goes, every tone sounds once and in order, each with
// its note, and the name comes at once after the last.
func TestEveryToneOnce(t *testing.T) {
	const frame = 1.0 / 60
	last := introNotes[len(introNotes)-1].midi
	for _, c := range []struct {
		name  string
		share func(t float64) float64 // of the loading, at t
		ready float64                 // when the game is
		busy  func(t float64) float64 // how long the frame at t takes
	}{
		{name: "ready before the first tone",
			share: func(float64) float64 { return 0 }},
		{name: "fast", ready: 0.4,
			share: func(t float64) float64 { return t / 0.4 }},
		{name: "slow", ready: 20,
			share: func(t float64) float64 { return t / 20 }},
		{name: "uneven, in jumps", ready: 3,
			share: func(t float64) float64 {
				return math.Floor(t/1.4) * 0.45
			},
			busy: func(t float64) float64 {
				return 0.02 + 0.13*math.Abs(math.Sin(9*t))
			}},
		{name: "a share that goes back", ready: 4,
			share: func(t float64) float64 {
				return 0.5 + 0.4*math.Sin(5*t)
			}},
		{name: "ready long after the last tone", ready: 30,
			share: func(t float64) float64 { return t }},
		{name: "ready between two tones", ready: 1.05,
			share: func(float64) float64 { return 1 }},
	} {
		for _, mixed := range []bool{true, false} {
			now := 1.0
			var h heard
			l := climbing(&now, &h, mixed)
			var readyAt float64
			for l.sweepAt == 0 && now < 60 {
				if now-1 >= c.ready && !l.loaded {
					l.MarkLoaded()
					readyAt = now
				}
				l.want = max(l.want, int(c.share(now-1)*8+1e-9))
				l.advance(now)
				if c.busy != nil {
					now += c.busy(now)
				} else {
					now += frame
				}
			}
			checkScale(t, c.name, l, h, mixed)
			// the rest runs, and the name follows: no more
			// than all of the scale and a few frames
			if d := l.sweepAt - readyAt; d > 8*RunStep+0.35 {
				t.Errorf("%s: the name came %.2f s after "+
					"the game was ready", c.name, d)
			}
			if c.ready == 30 && (h.midi[len(h.midi)-1] != last ||
				l.sweepAt-readyAt > 0.001) {
				t.Errorf("%s: it did not wait calmly", c.name)
			}
		}
	}
}

// checkScale wants every tone once and in order, no two closer than a run.
func checkScale(t *testing.T, name string, l *Screen, h heard, mixed bool) {
	t.Helper()
	var want []int
	for _, n := range introNotes {
		want = append(want, n.midi)
	}
	if !slices.Equal(h.midi, want) {
		t.Fatalf("%s: it played %v, want %v", name, h.midi, want)
	}
	for i := range h.at {
		if d := math.Abs(l.notes[i].at - h.at[i]); mixed && d > 1e-6 {
			t.Errorf("%s: tone %d is %.3f s from its note",
				name, i, d)
		}
		if i == 0 || !mixed {
			continue
		}
		step := h.at[i] - h.at[i-1]
		if step < RunStep-1e-6 {
			t.Errorf("%s: tone %d comes %.3f s after the last",
				name, i, step)
		}
		if l.runAt > 0 && i > l.runFrom &&
			math.Abs(step-RunStep) > 1e-6 {
			t.Errorf("%s: the run is uneven, %.3f s", name, step)
		}
	}
}
