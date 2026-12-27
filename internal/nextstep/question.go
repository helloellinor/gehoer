package nextstep

import (
	"math/rand"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
)

// Question is where the player stands in the scale, and the neighbour that
// is to be found. It draws nothing and sounds nothing.
type Question struct {
	Scale int          // its place in drill.Shapes[KindScale]
	Tones []gamut.Tone // the scale, the tonic first and last

	At   int  // the tone the player stands on
	Down bool // the way to go

	// Walk: the scale is built from the tonic, step by step, up and then
	// down again. After it the steps are asked from anywhere.
	Walk bool
	// Keys are the two keys to choose between, as tones; whole tells that
	// there is no such help, and the whole keyboard is open.
	Keys  [2]int
	Whole bool

	Missed bool // answered wrong: the right one is shown, to be played
	Wrong  int  // the tone played then
	Found  bool // the right one is played

	NewKey bool // the key is another than the question's before

	again []again // the steps missed, on their way back
	last  drill.ScaleStep
}

// again is a missed step, and how many questions there are till it comes.
type again struct {
	step drill.ScaleStep
	in   int
}

// comesBack is how many questions after a miss the step is asked anew.
const comesBack = 2

// walkFrom is how many steps of a scale must be new or missed for it to be
// built from the tonic first.
const walkFrom = 4

// Sure tells how sure the player is of a step (drill.Progress.Sureness).
type Sure func(drill.ScaleStep) int

// top is the place of the upper tonic.
func (q *Question) top() int { return len(q.Tones) - 1 }

// Target is the place of the tone to be found.
func (q *Question) Target() int {
	if q.Down {
		return q.At - 1
	}
	return q.At + 1
}

// Step is the step asked.
func (q *Question) Step() drill.ScaleStep {
	return drill.ScaleStep{Scale: q.Scale, Lower: min(q.At, q.Target()),
		Down: q.Down}
}

// Size is how many half steps there are from tone i of the scale to the
// one over it.
func (q *Question) Size(i int) int {
	return q.Tones[i+1].Midi - q.Tones[i].Midi
}

// Marks reports whether the step from tone i up is what marks the scale:
// the augmented second where it has one, and else the half steps.
func (q *Question) Marks(i int) bool {
	if q.augmented() {
		return q.Size(i) == 3
	}
	return q.Size(i) == 1
}

// augmented reports whether the scale has a step of three half steps.
func (q *Question) augmented() bool {
	for i := range q.top() {
		if q.Size(i) == 3 {
			return true
		}
	}
	return false
}

// steps are all the steps of the scale, up and down.
func (q *Question) steps() (all []drill.ScaleStep) {
	for i := range q.top() {
		s := drill.ScaleStep{Scale: q.Scale, Lower: i}
		all = append(all, s)
		s.Down = true
		all = append(all, s)
	}
	return all
}

// firstTonic is the key a scale is met in: d for major, where the white
// keys alone do not give the scale away, and c for the others.
func firstTonic(scale int) int {
	if scale == 0 {
		return gamut.MiddleC + 1
	}
	return gamut.MiddleC
}

// Begin starts a scale: built from the tonic when much of it is new, and
// else asked from anywhere at once.
func (q *Question) Begin(scale int, sure Sure) {
	*q = Question{Scale: scale, NewKey: true}
	q.setTonic(firstTonic(scale))
	unsure := 0
	for _, s := range q.steps() {
		if sure(s) == 0 {
			unsure++
		}
	}
	if q.Walk = unsure >= walkFrom; !q.Walk {
		q.draw(sure)
	}
	q.offer(sure)
}

// setTonic writes the scale on a tonic, counted in letters.
func (q *Question) setTonic(tonic int) {
	q.Tones, _ = gamut.Spell(drill.Shapes[drill.KindScale][q.Scale], tonic)
}

// Next goes on from a tone that is found.
func (q *Question) Next(sure Sure) {
	q.last = q.Step()
	q.Missed, q.Found, q.NewKey = false, false, false
	switch {
	case !q.Walk:
		q.draw(sure)
	case !q.Down:
		// on up, and at the top round
		q.At = q.Target()
		q.Down = q.At == q.top()
	case q.Target() > 0:
		q.At = q.Target()
	default:
		q.Walk = false // home again
		q.draw(sure)
	}
	q.offer(sure)
}

// draw picks the step to ask from anywhere in the scale: a missed one whose
// turn has come, or else one by chance, the unsure ones more often, and
// what marks the scale more often. Once all are fairly sure, the key moves.
func (q *Question) draw(sure Sure) {
	for i := range q.again {
		q.again[i].in--
	}
	step, back := q.comeBack()
	if !back {
		step = q.chance(sure)
	}
	q.At, q.Down = step.Lower, step.Down
	if step.Down {
		q.At++
	}
	for _, s := range q.steps() {
		if sure(s) < 2 {
			return
		}
	}
	q.move()
}

// comeBack takes out the missed step whose turn it is, if any.
func (q *Question) comeBack() (drill.ScaleStep, bool) {
	for i, a := range q.again {
		if a.in <= 0 {
			q.again = append(q.again[:i], q.again[i+1:]...)
			return a.step, true
		}
	}
	return drill.ScaleStep{}, false
}

// chance draws a step, never the last one again.
func (q *Question) chance(sure Sure) drill.ScaleStep {
	var pool []drill.ScaleStep
	for _, s := range q.steps() {
		if s == q.last {
			continue
		}
		weight := 1 + drill.SurestStep - sure(s)
		if q.Marks(s.Lower) {
			weight *= 2
		}
		for range weight {
			pool = append(pool, s)
		}
	}
	return pool[rand.Intn(len(pool))]
}

// move sets the scale in another key that is simple to write, on one of the
// white keys from c up to g.
func (q *Question) move() {
	was := q.Tones[0].Diatonic
	shape := drill.Shapes[drill.KindScale][q.Scale]
	var keys []int
	for d := gamut.MiddleC; d <= gamut.MiddleC+4; d++ {
		if _, simple := gamut.Spell(shape, d); simple && d != was {
			keys = append(keys, d)
		}
	}
	q.setTonic(keys[rand.Intn(len(keys))])
	q.NewKey = true
}

// offer finds the two keys to choose between, or opens the whole keyboard
// once the step has been found before.
func (q *Question) offer(sure Sure) {
	from, to := q.Tones[q.At].Midi, q.Tones[q.Target()].Midi
	q.Whole = sure(q.Step()) > 0
	way, size := 1, to-from
	if q.Down {
		way, size = -1, from-to
	}
	q.Keys = [2]int{to, from + way*q.other(size, from, way)}
	if q.Keys[0] > q.Keys[1] {
		q.Keys[0], q.Keys[1] = q.Keys[1], q.Keys[0]
	}
}

// other is the size of step that stands against the right one. A whole step
// stands against a half step, and in a scale with an augmented second by
// turns against that, so the pair itself never tells: but never under the
// tonic, where the keys end.
func (q *Question) other(size, from, way int) int {
	if size != 2 {
		return 2
	}
	room := from+way*3 >= q.Tones[0].Midi
	if room && q.augmented() && rand.Intn(2) == 0 {
		return 3
	}
	return 1
}

// Answer takes the tone played. first tells that it is the question's
// answer, right or not; after a miss the right one is only to be played.
func (q *Question) Answer(midi int) (first, right bool) {
	if q.Found {
		return false, false
	}
	right = midi == q.Tones[q.Target()].Midi
	first = !q.Missed
	if first && !right {
		q.Missed, q.Wrong = true, midi
		q.again = append(q.again, again{q.Step(), comesBack})
	}
	q.Found = right
	return first, right
}
