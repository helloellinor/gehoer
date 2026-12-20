package piano

import "gehoer/internal/look"

// A Surface is the piano as the game shows it: how far down each key
// is, and (in time) the picture of the piano. The game hands it a Frame
// each frame, saying what the keys should show; the Surface moves the
// keys towards it.
type Surface struct {
	depth    [24]float32 // 0 up, 1 all the way down
	struckAt [24]float64 // when the key was last struck
}

// A Frame is what the game wants the piano to show in one frame. The
// game builds a new one each frame and hands it to Surface.Render.
// Index i of each array is the key i semitones above the piano's
// lowest c.
type Frame struct {
	Held int      // the key a finger holds down, -1 for none
	Lit  [24]bool // keys held down in colour, as their tones sound
	// Lift is a lit key let up for a moment, between two strokes
	// of the same key
	Lift [24]bool
}

// strikeTime is how long a struck key stays down, in seconds.
const strikeTime = 0.12

// Strike starts the press animation of a key: it goes down, and comes
// up again after strikeTime unless it is held or lit.
func (s *Surface) Strike(pitch int) { s.struckAt[pitch] = look.Seconds() }

// Depths is how far down each key is now.
func (s *Surface) Depths() *[24]float32 { return &s.depth }

// Render moves each key a step towards where the frame wants it.
func (s *Surface) Render(f *Frame) {
	s.animate(f)
}

// animate moves each key a step towards where f wants it: down while
// held, lit or just struck, else up. The step is a fixed share of the
// way that is left, so a key moves fast at first and slows as it
// arrives.
func (s *Surface) animate(f *Frame) {
	now := look.Seconds()
	step := min(1, look.FrameSeconds()*28)
	for i := range s.depth {
		want := float32(0)
		struck := now-s.struckAt[i] < strikeTime
		if i == f.Held || struck || f.Lit[i] {
			want = 1
		}
		if f.Lift[i] {
			want = 0 // up between the two strokes
		}
		s.depth[i] += (want - s.depth[i]) * step
		if want == 0 && s.depth[i] < 0.001 {
			// at rest: no endless tiny changes to draw
			s.depth[i] = 0
		}
	}
}
