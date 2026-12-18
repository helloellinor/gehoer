package game

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Luck and praise: the words for a run of right answers, the luck that
// now and then multiplies the points, and the moods each level shows in.

// praise is the word for a combo milestone, or "" between them.
func praise(streak int) string {
	switch {
	case streak == 2:
		return "Bra!"
	case streak == 3:
		return "Sånn, ja!"
	case streak == 5:
		return "Strålande!"
	case streak == 7:
		return "Fantastisk!"
	case streak >= 10 && streak%5 == 0:
		return "Utruleg!"
	}
	return ""
}

// surprise is the luck of a right answer, r drawn from 0 to 1: mostly
// nothing, now and then three times the points, very seldom ten. Not
// knowing when is what keeps one playing.
func surprise(r float64) (times int, word string) {
	for _, l := range luckLevels {
		if r < l.chance {
			return l.times, l.word
		}
		r -= l.chance
	}
	return 1, ""
}

// luckLevels are the steps of luck, biggest first: the more points, the
// stronger the word, and the more the flash does (level, see drawJuice)
var luckLevels = []struct {
	times  int
	word   string
	chance float64
}{
	{10, "Jackpot!", jackpotChance},
	{5, "Rått!", fiveChance},
	{3, "Knallbra!", tripleChance},
	{2, "Flott!", doubleChance},
}

// The chances of luck, together one right answer in twenty. Until
// 2026-12-18 they were 0.01, 0.02, 0.05 and 0.125, together one in five:
// so often that luck was no surprise, it was noise in the feedback, and
// it turned the ear towards points. Nothing shows random point
// multipliers help anyone learn (docs/learning-loop-research.md,
// recommendation 2). To go back, put the old numbers back.
const (
	surpriseFrom  = 3     // right answers in a run before luck may strike
	jackpotChance = 0.005 // one right answer in two hundred
	fiveChance    = 0.01  // one in a hundred
	tripleChance  = 0.015 // one in about seventy
	doubleChance  = 0.02  // one in fifty
)

// luckLevel is the level of a word of luck: 1 Flott, 2 Knallbra, 3 Rått,
// 4 Jackpot; 0 for none.
func luckLevel(word string) int {
	for i, l := range luckLevels {
		if l.word == word {
			return len(luckLevels) - i
		}
	}
	return 0
}

// The moods of the levels, the same wherever they show: Flott a calm
// gold that swells softly; Knallbra gold that beats once; Rått blue that
// dances; Jackpot every colour, and the picture jumps.

// moodInk is the colour of a level's mood at t seconds, for the i-th
// letter or digit: Jackpot runs through the colours of the game.
func moodInk(level int, t float64, i int) rl.Color {
	switch {
	case level >= 4:
		rainbow := []rl.Color{look.Star, look.Right, look.Blue, look.Wrong}
		return rainbow[(int(t*8)+i)%len(rainbow)]
	case level == 3:
		return look.Blue
	}
	return look.Star
}

// moodBeat is how much a level's mood swells (see swell).
func moodBeat(level int) float32 {
	return []float32{0.14, 0.18, 0.28, 0.3, 0.4}[min(level, 4)]
}

// moodSize is the size of the points risen from a right answer.
func moodSize(level int) float32 {
	return []float32{30, 36, 42, 50, 60}[min(level, 4)]
}

// rhymes are said before an interval's name, rhyming with it: «Fint,
// rein kvint.» Only in nynorsk and bokmål.
var rhymes = map[string]string{
	"rein kvart":  "Du er smart",
	"tritonus":    "Bonus",
	"vesle sekst": "Dine evner veks",
	"stor sekst":  "Perfekt",
	"rein kvint":  "Fint",
	"stor septim": "Sublim",
}

// electric reports whether a right answer earns «Du er elektrisk!»: the
// eighth right in a row or later, given within 1.2 seconds of the tones.
func electric(streak int, thinking float64) bool {
	return streak >= 8 && thinking < 1.2
}
