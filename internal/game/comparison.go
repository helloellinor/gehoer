package game

import "gehoer/internal/quiz"

// comparison is the difference played after a wrong answer: the right
// shape and the player's in turn, each named (startCompare). It knows
// which of them sounds when, and nothing else; the kind of question
// decides the parts (internal/quiz). The zero comparison is none.
//
// Where the difference is not played, it has the two take turns on a phone's
// staff all the same, without a sound (startSilent).
type comparison struct {
	parts  []quiz.Part
	end    float64 // when the last part has rung out
	silent float64 // when the silent turns began; 0: there are none
}

// The silent turns: how long each of the two stands on the staff, in seconds,
// and how many times yours come. A scale has eight notes to read.
const (
	silentTurn  = 2.0
	silentTimes = 2
)

// start takes up a comparison with these parts.
func (c *comparison) start(parts []quiz.Part, end float64) {
	*c = comparison{parts: parts, end: end}
}

// startSilent has the right tones and yours take turns from now on, and the
// right ones stay in the end. Nothing sounds, and nothing is playing.
func (c *comparison) startSilent(now float64) {
	*c = comparison{silent: now}
}

// stop lets go of it, the silent turns too.
func (c *comparison) stop() { c.parts, c.silent = nil, 0 }

// playing reports whether there is one, also after it has rung out: it
// stands until the next question, or until something else is played.
func (c *comparison) playing() bool { return c.parts != nil }

// silentNow reports whether the silent turns are still going.
func (c *comparison) silentNow(now float64) bool {
	return c.silent > 0 && now < c.silent+2*silentTimes*silentTurn
}

// yoursNow reports whether it is yours that stand on the staff now, where the
// two have no room beside each other: as they sound, or at their silent turn.
func (c *comparison) yoursNow(now float64) bool {
	if c.silentNow(now) {
		return int((now-c.silent)/silentTurn)%2 == 1
	}
	part, _, _ := c.sounding(now)
	return part.Yours
}

// partEnd is when the part sounding at t ends: where the next begins, or
// the comparison's end.
func (c *comparison) partEnd(t float64) float64 {
	for _, p := range c.parts {
		if p.At > t+0.01 {
			return p.At
		}
	}
	return c.end
}

// sounding is the part that sounds now, and when it ends; ok is false
// before the first and after the last.
func (c *comparison) sounding(now float64) (part quiz.Part, end float64,
	ok bool) {
	for i, p := range c.parts {
		end = c.end
		if i+1 < len(c.parts) {
			end = c.parts[i+1].At
		}
		if p.At <= now && now < end {
			return p, end, true
		}
	}
	return quiz.Part{}, 0, false
}
