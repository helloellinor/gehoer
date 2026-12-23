package run

import fsrs "github.com/open-spaced-repetition/go-fsrs/v4"

// slowAfter is how long one may think, in seconds, before a right answer
// is Hard.
const slowAfter = 10

// Grade is how an answer grades its card: wrong is Again, right is Good,
// and right after listening again or thinking for long is Hard. replays is
// how often the question was played again before the answer, and thinking
// the seconds from its last tone.
func Grade(correct bool, replays int, thinking float64) fsrs.Rating {
	switch {
	case !correct:
		return fsrs.Again
	case replays > 0 || thinking > slowAfter:
		return fsrs.Hard
	}
	return fsrs.Good
}
