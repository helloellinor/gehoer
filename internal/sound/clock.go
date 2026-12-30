package sound

import (
	"math"
	"slices"
)

// clock tells which second of the track is heard at a moment. The two run
// alike but for a hair (some 50 millionths), so all it needs is the moment
// second 0 was heard. The platform is asked for that again and again: each
// answer is some thousandths off, and their middle one is right.
type clock struct {
	zero  float64   // when second 0 was heard
	known bool      // the platform has told; else it is a guess
	seen  []float64 // the last answers
	odd   []float64 // the last ones, when they are far from zero
	// missed is how many times in a row the platform could not tell,
	// though it has told before
	missed int
	jumps  int     // times zero was found to be another
	next   float64 // when to ask again
}

const (
	seenMost = 9 // answers kept: the middle one of them is taken
	oddMost  = 3 // so many in a row far off, and zero is another
	// missedMost is how many times in a row the platform may fail to
	// tell before it is taken to have stopped: about a second, asked
	// every askEvery. Till then what it last told holds.
	missedMost = 5
	// jumpAt is how far off, in seconds, an answer must be to be odd;
	// a guess goes by the mixer's pieces, which are rough
	jumpAt      = 0.015
	jumpAtGuess = 0.08
	// askEvery is how often the platform is asked when it is settled
	askEvery = 0.2
	// guessedDelay is what the output is taken to delay the sound by
	// where the platform cannot tell
	guessedDelay = 0.05
)

// due tells whether the platform is to be asked at the moment now: at
// every frame till it has settled, and when the last answer was odd; but
// not at once again when it could not tell.
func (c *clock) due(now float64) bool {
	if c.missed > 0 {
		return now >= c.next
	}
	return len(c.seen) < seenMost || len(c.odd) > 0 || now >= c.next
}

// take takes in an answer, got at the moment now.
func (c *clock) take(now, zero float64, known bool) {
	c.next = now + askEvery
	if !known && c.known && len(c.seen) > 0 {
		// a guess in place of what it told would be another delay
		if c.missed++; c.missed < missedMost {
			return
		}
	}
	c.missed = 0
	if known != c.known || len(c.seen) == 0 {
		if len(c.seen) > 0 && math.Abs(zero-c.zero) > jumpAt {
			c.jumps++
		}
		c.known, c.zero = known, zero
		c.seen, c.odd = append(c.seen[:0], zero), c.odd[:0]
		return
	}
	limit := jumpAt
	if !known {
		limit = jumpAtGuess
	}
	if math.Abs(zero-c.zero) <= limit {
		c.odd = c.odd[:0]
		if len(c.seen) == seenMost {
			c.seen = append(c.seen[:0], c.seen[1:]...)
		}
		c.seen = append(c.seen, zero)
		c.zero = middle(c.seen)
		return
	}
	// far off: a slip, or another output
	c.odd = append(c.odd, zero)
	if len(c.odd) < oddMost {
		return
	}
	c.seen = append(c.seen[:0], c.odd...)
	c.odd = c.odd[:0]
	c.zero = middle(c.seen)
	c.jumps++
}

// middle is the middle one of v by size.
func middle(v []float64) float64 {
	var in [seenMost]float64
	s := in[:copy(in[:], v)]
	slices.Sort(s)
	return s[len(s)/2]
}
