package game

import "gehoer/internal/quiz"

// comparison is the difference played after a wrong answer: the right
// shape and the player's in turn, each named (startCompare). It knows
// which of them sounds when, and nothing else; the kind of question
// decides the parts (internal/quiz). The zero comparison is none.
type comparison struct {
	parts []quiz.Part
	end   float64 // when the last part has rung out
}

// start takes up a comparison with these parts.
func (c *comparison) start(parts []quiz.Part, end float64) {
	c.parts, c.end = parts, end
}

// stop lets go of it.
func (c *comparison) stop() { c.parts = nil }

// playing reports whether there is one, also after it has rung out: it
// stands until the next question, or until something else is played.
func (c *comparison) playing() bool { return c.parts != nil }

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
