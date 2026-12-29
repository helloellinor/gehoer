package drill

import "fmt"

// How well each shape is known, and the medal that earns. Every
// interval, chord and scale has medals of its own, won by right answers
// to that very shape, wherever it was asked.
//
// Nothing here is saved. A Mastery is counted from the answer log when
// the game starts (CountMastery) and goes on from there (Mastery.Add).
// The medals won are saved in Progress.Medals, by MedalKey, and are
// never lost again. The game keeps the two together, and says so when a
// new medal is won (internal/game/medals.go).

// The levels of a medal, as Progress.Medals keeps them: none yet, then
// bronze, silver and gold, each over the one before. They are saved as
// numbers, so the order stays.
const (
	MedalNone = iota
	MedalBronze
	MedalSilver
	MedalGold
)

// medalRules: a medal is the share right, not a count. Of the last
// answers to the shape, so many must be right; fewer answers than that
// and the share is not yet sure, so no medal.
var medalRules = [...]struct {
	last int // of the last this many answers to it
	need int // at least this many right
}{
	MedalBronze: {10, 6},  // 60 %
	MedalSilver: {20, 16}, // 80 %
	MedalGold:   {30, 27}, // 90 %
}

// recentKept is how many of the last answers to each shape are kept: as
// many as the gold medal looks at.
const recentKept = 30

// Mastery is what is known of one shape: its right answers in all, and
// the last answers to it, the newest last, true for right.
type Mastery struct {
	Right  int
	Recent []bool
}

// CountMastery counts answers, oldest first, by the shape that was
// asked. Its keys are those of MedalKey.
func CountMastery(answers []AnswerRecord) map[string]*Mastery {
	known := map[string]*Mastery{}
	for _, r := range answers {
		key := MedalKey(Kind(r.Kind), r.Shape, r.Bass())
		if known[key] == nil {
			known[key] = &Mastery{}
		}
		known[key].Add(r.Right())
	}
	return known
}

// Add counts one more answer to the shape.
func (m *Mastery) Add(right bool) {
	if right {
		m.Right++
	}
	m.Recent = append(m.Recent, right)
	if len(m.Recent) > recentKept {
		m.Recent = m.Recent[len(m.Recent)-recentKept:]
	}
}

// Struggled reports whether the shape is one usually got wrong: of its
// last 10 answers (4 at least), fewer than half right.
func (m *Mastery) Struggled() bool {
	last := newest(m.Recent, 10)
	return len(last) >= 4 && 2*countRight(last) < len(last)
}

// MissedLast reports whether the last answer to the shape was wrong.
func (m *Mastery) MissedLast() bool {
	n := len(m.Recent)
	return n > 0 && !m.Recent[n-1]
}

// GradeUp is the shape's new grade, of its last 10 answers, if a right
// answer now lifts it; else 0. Not before 5 answers: fewer tell little.
func (m *Mastery) GradeUp() int {
	if len(m.Recent) < 4 {
		return 0
	}
	// a slice of its own: the answer is only supposed
	after := append(append([]bool{}, m.Recent...), true)
	g := grade(newest(after, 10))
	if g > grade(newest(m.Recent, 10)) {
		return g
	}
	return 0
}

// Medal is the highest medal the answers so far earn. The one the
// player has may be higher, won before some of them were forgotten.
func (m *Mastery) Medal() int {
	best := MedalNone
	for level := MedalBronze; level <= MedalGold; level++ {
		r := medalRules[level]
		if len(m.Recent) < r.last ||
			countRight(newest(m.Recent, r.last)) < r.need {
			break
		}
		best = level
	}
	return best
}

// MedalKey names a shape in Progress.Medals: "kind/shape", and the bass
// mark after it in the bass clef, whose medals are its own. It is saved,
// so it never changes.
func MedalKey(k Kind, shape int, bass bool) string {
	key := fmt.Sprintf("%d/%d", k, shape)
	if bass {
		key += BassMark
	}
	return key
}

// grade is the Norwegian school grade, 1 to 6, of the share right in
// answers: 90 % a 6, 80 % a 5, 60 % a 4, 40 % a 3, 20 % a 2.
func grade(answers []bool) int {
	p := 100 * countRight(answers) / len(answers)
	for i, at := range []int{90, 80, 60, 40, 20} {
		if p >= at {
			return 6 - i
		}
	}
	return 1
}

// newest is the last n of answers, or all when there are fewer.
func newest(answers []bool, n int) []bool {
	return answers[max(0, len(answers)-n):]
}

func countRight(answers []bool) (n int) {
	for _, right := range answers {
		if right {
			n++
		}
	}
	return n
}
