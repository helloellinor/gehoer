// Package praise is the scoring of the game, without the game: the
// points a right answer earns, the luck that now and then multiplies
// them, the ranks every point counts towards, and which word leads the
// praise of a right answer.
//
// It only decides. What is seen, heard and felt of it (the flash, the
// sparks, the buzz, the voice) stays in the game.
package praise

// Cheer is the praise for so many right answers in a row, or "" where
// there is none. The first after a miss has its own: warm words are not
// only for those who get many right.
func Cheer(streak int) string {
	switch {
	case streak == 1, streak == 3:
		return "Sånn, ja!"
	case streak == 2:
		return "Bra!"
	case streak == 5:
		return "Strålande!"
	case streak == 7:
		return "Fantastisk!"
	case streak >= 10 && streak%5 == 0:
		return "Utruleg!"
	}
	return ""
}

// electric reports whether a right answer earns «Du er elektrisk!»: the
// eighth right in a row or later, given within 1.2 seconds of the tones.
func electric(streak int, thinking float64) bool {
	return streak >= 8 && thinking < 1.2
}
