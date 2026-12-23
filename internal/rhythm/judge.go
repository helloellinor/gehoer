package rhythm

import (
	"math"

	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// How the player's strokes are timed and judged against the bar, and
// how the answer is kept as a card. The round itself is in round.go.

// firstTap is when the player first struck, with either hand.
func (r *round) firstTap() (at float64, any bool) {
	for h := 0; h < r.hands(); h++ {
		if len(r.taps[h]) > 0 && (!any || r.taps[h][0] < at) {
			at, any = r.taps[h][0], true
		}
	}
	return at, any
}

// barStart is when the player's bar begins on the click: the bar line
// whose first note lies nearest the first stroke. Strokes are drawn
// and judged from it, as the cursor goes (Sak 231).
func (r *round) barStart() float64 {
	t0, _ := r.firstTap()
	o0, _ := r.span()
	bar := drill.RhythmBeats * r.beat
	return r.at + math.Round((t0-r.at-o0*r.beat)/bar)*bar
}

// span is where the bar's strokes begin and end, in beats, over both
// hands.
func (r *round) span() (first, last float64) {
	first = drill.RhythmBeats
	for h := 0; h < r.hands(); h++ {
		if on := r.onsets[h]; len(on) > 0 {
			first = min(first, on[0])
			last = max(last, on[len(on)-1])
		}
	}
	return first, last
}

// letGo notes the moment hand h's open stroke is let go: the key
// comes up, or the mouse button or the finger on its pad does.
func (r *round) letGo(h int, pads []control.Button, key int32,
	now float64) {
	n := len(r.lifts[h])
	if n == 0 || r.lifts[h][n-1] >= 0 {
		return
	}
	down := control.HeldOf(pads, h)
	if r.via[h] {
		down = rl.IsKeyDown(key)
	}
	if !down {
		r.lifts[h][n-1] = now
	}
}

// held reports whether hand h's last stroke is still down.
func (r *round) held(h int) bool {
	n := len(r.lifts[h])
	return n > 0 && r.lifts[h][n-1] < 0
}

// wait is how many beats after the first stroke the bar is judged:
// 0.9 after the last stroke, and a little past holdTolerance after
// the end of a last note that must be held (heldBeats): so a last
// note held too long is seen to be, and is wrong (Sak 228).
func (r *round) wait() float64 {
	first, last := r.span()
	w := last - first + 0.9
	for h := 0; h < r.hands(); h++ {
		on, d := r.onsets[h], r.durs[h]
		n := len(on)
		if n == 0 || len(d) != n {
			continue
		}
		if d[n-1] >= heldBeats {
			w = max(w, on[n-1]+d[n-1]+holdTolerance+0.15-first)
		}
	}
	return w
}

// heldBeats is how long a note is, in beats, before its stroke must
// be held: ta-a and longer. A clap is not held, and the test claps
// (.context/rhythm-design.md); holding every quarter and eighth was
// where the user got stuck (2026-12-18). Shorter notes are a tap.
const heldBeats = 2

// holdTolerance is how far from its end a held stroke may be let go,
// in beats: loose, half a beat either way.
const holdTolerance = 0.5

// heldRight reports whether stroke i of hand h was held its length,
// when it must be (heldBeats): let go within holdTolerance of its
// end, so a half note from 1.5 beats to 2.5. A stroke with no known
// release is not judged.
func (r *round) heldRight(h, i int) bool {
	if i >= len(r.durs[h]) || i >= len(r.lifts[h]) || r.lifts[h][i] < 0 {
		return true
	}
	d := r.durs[h][i]
	if d < heldBeats {
		return true // a tap
	}
	held := (r.lifts[h][i] - r.taps[h][i]) / r.beat
	return held <= d+holdTolerance && held >= d-holdTolerance
}

// rhythmTolerance is how far from its time a stroke may come, in
// beats: 0.12 of a beat (90 ms at 80 a minute), and never more than
// 0.4 of the shortest way between two strokes of the hand: 0.3 left
// sixteenths 68 ms, too strict (Sak 227). A fifth of a beat was too
// forgiving (Sak 173).
//
// The 0.12 was found in time: at a tempo the player chose it stays as
// many milliseconds as at the stage's own, which is scale (tempoScale)
// times as many beats. Slowed down, a bar is easier to follow and as
// strict to hit. The 0.4 is a share of the way between two strokes, and
// so follows the tempo.
func rhythmTolerance(onsets []float64, scale float64) float64 {
	tol := 0.12 * scale
	for i := 1; i < len(onsets); i++ {
		tol = math.Min(tol, 0.4*(onsets[i]-onsets[i-1]))
	}
	return tol
}

// judgeRhythm compares the strokes with the bar, both on the click. Every
// answer comes here, and once: a bar heard again is done already.
func (p *Page) judgeRhythm() {
	r := &p.round
	r.state = rhythmDone
	// a stroke still held is let go now
	for h := range r.lifts {
		for i, l := range r.lifts[h] {
			if l < 0 {
				r.lifts[h][i] = look.Seconds()
			}
		}
	}
	r.good = p.rhythmRight()
	if r.step == drill.StepCorrect {
		r.good = r.chosen == r.changed
	}
	p.cardRhythm()
	r.asked++
	if r.good {
		r.right++
		p.Pop.Play()
	} else {
		p.Click.Play()
	}
	p.Frame.Counted(r.good)
}

// cardRhythm keeps the bar as a card: in a lesson it is met, in
// gjentaking it is graded. Free practice and listening keep none.
func (p *Page) cardRhythm() {
	r := &p.round
	switch {
	case r.cardID != "":
		rating := fsrs.Good
		if !r.good {
			rating = fsrs.Again
		} else if r.retried {
			rating = fsrs.Hard
		}
		p.Cards.Review(r.cardID, rating)
	case r.p >= 0 && !r.listen:
		c := drill.RhythmCard{Stage: p.Programs[r.p].Stage,
			Task: drill.TaskRead, Bars: r.bars}
		switch {
		case r.step == drill.StepCorrect:
			c.Task = drill.TaskCorrect
		case r.step < drill.StepReadNamed: // heard first
			c.Task = drill.TaskEcho
		}
		p.Cards.IntroduceID(drill.RhythmCardID(c))
	}
}

// rhythmRight marks which strokes came at their time (hit) and
// reports whether the whole bar was right: each hand as many strokes
// as its line has, each in time.
func (p *Page) rhythmRight() bool {
	r := &p.round
	d := r.barStart() // on the click: late is late
	good := true
	for h := 0; h < r.hands(); h++ {
		on, taps := r.onsets[h], r.taps[h]
		r.hit[h] = make([]bool, len(taps))
		good = good && len(taps) == len(on)
		tol := rhythmTolerance(on, r.tempoScale())
		for i, t := range taps {
			if i >= len(on) {
				break
			}
			got := (t - d) / r.beat
			r.hit[h][i] = math.Abs(got-on[i]) <= tol &&
				r.heldRight(h, i)
			good = good && r.hit[h][i]
		}
	}
	return good
}
