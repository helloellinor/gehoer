package praise

// Luck is the luck of a right answer, its level: the more points, the
// stronger the word, and the more the flash does (the game's drawJuice).
type Luck int

// The levels of luck, from none to the biggest.
const (
	NoLuck  Luck = iota
	Double       // ×2, «Flott!»
	Triple       // ×3, «Knallbra!», in turn with «Trippel!» (TripleWord)
	Five         // ×5, «Rått!»
	Jackpot      // ×10, «Jackpot!»
)

// levels are the steps of luck, biggest first.
var levels = []struct {
	luck   Luck
	times  int
	word   string
	chance float64
}{
	{Jackpot, 10, "Jackpot!", jackpotChance},
	{Five, 5, "Rått!", fiveChance},
	{Triple, 3, "Knallbra!", tripleChance},
	{Double, 2, "Flott!", doubleChance},
}

// The chances of luck, together one right answer in twenty. Until
// 2026-12-18 they were 0.01, 0.02, 0.05 and 0.125, together one in five:
// so often that luck was no surprise, it was noise in the feedback, and
// it turned the ear towards points. Nothing shows random point
// multipliers help anyone learn (docs/learning-loop-research.md,
// recommendation 2). To go back, put the old numbers back.
const (
	surpriseFrom  = 3     // luck may strike from the third right in a run
	jackpotChance = 0.005 // one right answer in two hundred
	fiveChance    = 0.01  // one in a hundred
	tripleChance  = 0.015 // one in about seventy
	doubleChance  = 0.02  // one in fifty
)

// surprise is the luck of a right answer, r drawn from 0 to 1: mostly
// nothing, now and then more points, twice as many most often and ten
// times as many most seldom. Not knowing when is what keeps one playing.
func surprise(r float64) Luck {
	for _, l := range levels {
		if r < l.chance {
			return l.luck
		}
		r -= l.chance
	}
	return NoLuck
}

// Word is what is said of the luck: «Flott!» up to «Jackpot!»; "" for
// none.
func (l Luck) Word() string {
	for _, v := range levels {
		if v.luck == l {
			return v.word
		}
	}
	return ""
}

// Times is how many times the points the luck makes them: 1 for none.
func (l Luck) Times() int {
	for _, v := range levels {
		if v.luck == l {
			return v.times
		}
	}
	return 1
}
