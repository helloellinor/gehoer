package nextstep

import (
	"slices"
	"testing"

	"gehoer/internal/drill"
)

const major, harmonic = 0, 2

// begin starts a scale that the player is n sure of.
func begin(scale, n int) (*Question, map[string]int, Sure) {
	drill.BuildShapes()
	known := map[string]int{}
	sure := func(s drill.ScaleStep) int {
		if k, ok := known[s.Key()]; ok {
			return k
		}
		return n
	}
	q := new(Question)
	q.Begin(scale, sure)
	return q, known, sure
}

// play answers with the right tone.
func (q *Question) play() { q.Answer(q.Tones[q.Target()].Midi) }

// A new scale is built from the tonic up, and down again.
func TestWalk(t *testing.T) {
	q, _, sure := begin(harmonic, 0)
	heard := []int{q.Tones[q.At].Midi}
	for q.Walk {
		heard = append(heard, q.Tones[q.Target()].Midi)
		q.play()
		q.Next(sure)
	}
	want := []int{60, 62, 63, 65, 67, 68, 71, 72,
		71, 68, 67, 65, 63, 62, 60}
	if !slices.Equal(heard, want) {
		t.Errorf("heard %v, want %v", heard, want)
	}
}

// The two keys are the right one and one of another size, the same way;
// every pair of sizes comes with either of its two right.
func TestTwoKeys(t *testing.T) {
	seen := map[[2]int]bool{} // the right size, and the other
	for range 40 {
		q, _, sure := begin(harmonic, 0)
		for q.Walk {
			from := q.Tones[q.At].Midi
			right := q.Tones[q.Target()].Midi - from
			a, b := q.Keys[0]-from, q.Keys[1]-from
			if a == right {
				a, b = b, a
			}
			if b != right || a == b || a*b <= 0 {
				t.Fatalf("the keys %v from %d to %d", q.Keys,
					from, right+from)
			}
			seen[[2]int{max(b, -b), max(a, -a)}] = true
			q.play()
			q.Next(sure)
		}
	}
	for _, pair := range [][2]int{{1, 2}, {2, 1}, {2, 3}, {3, 2}} {
		if !seen[pair] {
			t.Errorf("%d against %d never came", pair[0], pair[1])
		}
	}
}

// The help goes when a step is found, and is back once it is missed.
func TestWholeKeyboard(t *testing.T) {
	if q, _, _ := begin(major, 0); q.Whole {
		t.Error("a new step has no help")
	}
	q, _, _ := begin(major, 1)
	if q.Walk || !q.Whole {
		t.Error("known steps are not asked from anywhere, by ear alone")
	}
}

// A miss stays till the right tone is played, counts once, and comes back
// two questions later.
func TestMissComesBack(t *testing.T) {
	q, _, sure := begin(major, 1)
	missed := q.Step()
	first, right := q.Answer(q.Tones[q.At].Midi)
	if !first || right || !q.Missed || q.Found {
		t.Fatalf("a miss: %v %v %+v", first, right, q)
	}
	if first, _ = q.Answer(q.Tones[q.At].Midi); first || q.Found {
		t.Error("a second miss counts, or goes on")
	}
	if first, right = q.Answer(q.Tones[q.Target()].Midi); first ||
		!right || !q.Found {
		t.Error("the right tone does not go on, or counts")
	}
	for range comesBack {
		q.Next(sure)
		q.play()
	}
	if q.Step() != missed {
		t.Errorf("asked %+v, want %+v back", q.Step(), missed)
	}
}

// The key moves only when every step is fairly sure, and every step comes.
func TestKeys(t *testing.T) {
	for _, scale := range []int{major, harmonic} {
		for n := 1; n <= 2; n++ {
			q, _, sure := begin(scale, n)
			keys, steps := map[int]bool{}, map[string]bool{}
			for range 600 {
				keys[q.Tones[0].Midi] = true
				steps[q.Step().Key()] = true
				q.play()
				q.Next(sure)
			}
			if moved := len(keys) > 1; moved != (n == 2) {
				t.Errorf("scale %d, %d sure: keys %v", scale,
					n, keys)
			}
			if len(steps) != 14 {
				t.Errorf("scale %d: %d steps came", scale,
					len(steps))
			}
		}
	}
}

// What marks a scale: the augmented second, or in major the half steps.
func TestMarks(t *testing.T) {
	for scale, want := range map[int][]int{major: {2, 6}, harmonic: {5}} {
		q, _, _ := begin(scale, 0)
		var got []int
		for i := range q.top() {
			if q.Marks(i) {
				got = append(got, i)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("scale %d is marked by %v", scale, got)
		}
	}
}
