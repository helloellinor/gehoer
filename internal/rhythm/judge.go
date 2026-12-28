package rhythm

import (
	"math"

	"gehoer/internal/drill"
	"gehoer/internal/sound"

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
	bar := r.bar()
	return r.starts + math.Round((t0-r.starts-o0*r.beat)/bar)*bar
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

// wait is how many beats after the first stroke the bar is judged: 0.9
// after the last one is due.
func (r *round) wait() float64 {
	first, last := r.span()
	return last - first + 0.9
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
	r.good = p.rhythmRight()
	if r.step == drill.StepCorrect {
		r.good = r.chosen == r.changed
	}
	p.cardRhythm()
	r.asked++
	sounds := p.Click
	if r.good {
		r.right++
		sounds = p.Pop
	}
	p.put(sounds, p.mixed(), sound.AnswerGain)
	p.logStrokes()
	p.Frame.Counted(r.good)
}

// logStrokes writes to the log how far off the beat the bar was struck, all
// in all, and the output's delay: on a phone it tells whether the two are
// told apart as they should. Late is more than 0.
func (p *Page) logStrokes() {
	r := &p.round
	if p.Track == nil || r.step == drill.StepCorrect {
		return
	}
	d, off, n := r.barStart(), 0.0, 0
	for h := 0; h < r.hands(); h++ {
		for i, t := range r.taps[h] {
			if i < len(r.onsets[h]) {
				off += t - d - r.onsets[h][i]*r.beat
				n++
			}
		}
	}
	told := "guessed"
	if p.Track.Known() {
		told = "told"
	}
	rl.TraceLog(rl.LogInfo, "GEHOER: rhythm: strokes %+.0f ms off, "+
		"%d of them, output %.0f ms late (%s)",
		1000*off/float64(max(n, 1)), n,
		1000*(p.mixed()-p.now()), told)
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
	good := true
	for h := 0; h < r.hands(); h++ {
		taps := r.taps[h]
		r.hit[h] = make([]bool, len(taps))
		good = good && len(taps) == len(r.onsets[h])
		for i := range taps {
			r.hit[h][i] = r.inTime(h, i)
			good = good && r.hit[h][i]
		}
	}
	return good
}

// struckAt is where in the bar, in beats, stroke i of hand h fell: on the
// click, so late is late.
func (r *round) struckAt(h, i int) float64 {
	return (r.taps[h][i] - r.barStart()) / r.beat
}

// inTime tells whether stroke i of hand h came when note i of its line did.
func (r *round) inTime(h, i int) bool {
	on := r.onsets[h]
	return i < len(on) && math.Abs(r.struckAt(h, i)-on[i]) <=
		rhythmTolerance(on, r.tempoScale())
}

// shownAt is where in the bar stroke i of hand h is drawn. One in time
// stands on its mark, for so it felt: nobody hits the thousandth of a
// second, and a ball a little beside its mark looked like a fault. One out
// of time stands where it fell.
func (r *round) shownAt(h, i int) float64 {
	if r.inTime(h, i) {
		return r.onsets[h][i]
	}
	return r.struckAt(h, i)
}
