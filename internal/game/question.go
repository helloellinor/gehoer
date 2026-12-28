package game

import (
	"math/rand"
	"slices"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/quiz"
	"gehoer/internal/run"
)

// question is the question on the screen: what is run and set to be asked,
// what is asked now, and the answer given. Its methods tell what follows
// from that. It draws nothing and sounds nothing, and has no way to the
// Game: what it needs from there is handed to it, as the clef is
// (openLesson) and the host the kinds ask of (quizHost).
//
// The Game has it as g.q, so each place that reaches into it is seen. How
// the Game asks its questions is in asking.go, and takes answers, in
// answer.go.
type question struct {
	mode mode // what kind of exercise runs

	lesson drill.Lesson
	style  drill.Style

	// the kind of question asked, set by setKind alone: which it is, what
	// it does itself (asks, internal/quiz), and what is so for it (its
	// traits). kinds is where the kinds themselves lie
	kind   drill.Kind
	asks   quiz.Kind
	traits quiz.Traits
	kinds  quiz.Set

	// enabled: per choice; only free practice can switch choices off
	enabled []bool

	programBass bool // the program open is in the bass clef
	reviewBass  bool // the card asked in gjentaking is

	// reviewStaff is the longest staff a session of gjentaking may need
	// (longestCard); 0 in every other run
	reviewStaff float32

	// the two modes with a run of their own, by the rules in internal/run
	blitz      run.Blitz      // Spel, the endless game with lives
	weeklyTest run.WeeklyTest // Vekeprøve, while it is taken

	// the question asked now (g.q.Choice, g.q.Tones …), and the answer
	// given: its place among the choices, -1 for none
	quiz.Question
	answered bool
	chosen   int

	askedAt  float64 // when the current question started
	heardAt  float64 // when its last tone started: the thinking begins
	unlockAt float64 // answers are refused until the tones have sounded
	replays  int     // times the current question was played again
	wasAway  bool    // the player left the app while it stood open

	bonus bonus // the round that may follow a right answer (bonus.go)
}

// ---- what is set to be asked ----

// begin starts a run in mode m, with nothing left of the one before.
func (qn *question) begin(m mode) {
	qn.mode = m
	// the answer of a run before is not this one's: laid out with it, a
	// lesson with fewer choices fell over
	qn.answered, qn.chosen = false, -1
	qn.reviewStaff = 0
	qn.blitz = run.Blitz{}
	// a Vekeprøve left half way is not taken: it waits for the next
	// gjentaking, and nothing else is answered as it
	qn.weeklyTest = run.WeeklyTest{}
}

// setLesson makes l the lesson asked from: in its style, with every choice
// switched on.
func (qn *question) setLesson(l drill.Lesson) {
	qn.lesson, qn.style = l, l.Style
	qn.enabled = make([]bool, len(l.Choices))
	for i := range qn.enabled {
		qn.enabled[i] = true
	}
}

// bass reports whether the exercise is written in the bass clef. The tone
// ladder has a clef of its own (ladder.Question).
func (qn *question) bass() bool {
	if qn.mode == modeReview {
		return qn.reviewBass // the clef of the card asked
	}
	if qn.mode == modeBlitz {
		return qn.blitz.Bass // drawn for each question
	}
	return qn.programBass
}

// shift is how far the tones are moved down for the clef in use.
func (qn *question) shift() int {
	if qn.bass() {
		return gamut.BassShift
	}
	return 0
}

// silent reports whether the notes are read in silence: they are shown and
// nothing sounds until the answer (intervallbestemmelse).
func (qn *question) silent() bool { return qn.traits.Silent }

// shown reports whether the notes may be written before the answer: the
// read (augmented/diminished) lessons, and the silent programs.
func (qn *question) shown() bool {
	return qn.lesson.Written() || qn.silent()
}

// shapeOf is the shape of one of the lesson's choices.
func (qn *question) shapeOf(choice int) drill.Shape {
	return drill.Shapes[qn.kind][qn.lesson.Choices[choice]]
}

// widest is the shape among the lesson's choices that reaches highest over
// its root.
func (qn *question) widest() drill.Shape {
	best, top := drill.Shape{}, -1
	for c := range qn.lesson.Choices {
		sh := qn.shapeOf(c)
		if high := slices.Max(sh.Steps); high > top {
			best, top = sh, high
		}
	}
	return best
}

// styleLabel names the button for how the tones come; a press goes on to
// the next way (nextStyle).
func (qn *question) styleLabel() string { return drill.StyleNames[qn.style] }

func (qn *question) nextStyle() {
	qn.style = (qn.style + 1) % drill.StyleCount
}

// ---- the question asked now ----

// draw picks a random enabled choice to ask for. In Spel it draws the way
// the tones come and the clef too. asked is how many questions the run has
// asked, and total how many were answered.
func (qn *question) draw(asked, total int) (choice int) {
	if qn.mode == modeBlitz {
		qn.style = run.BlitzStyle(qn.blitz.Level, asked)
		qn.blitz.Bass = run.BlitzBass(qn.blitz.Level)
	}
	on := 0
	for _, e := range qn.enabled {
		if e {
			on++
		}
	}
	var pool []int
	for i, e := range qn.enabled {
		// with enough choices, do not ask the same thing twice in a row
		if e && (on < 4 || asked == 0 || i != qn.Choice) {
			pool = append(pool, i)
		}
	}
	if qn.mode == modeBlitz {
		return qn.blitz.Pick(pool, qn.lesson.Choices, total)
	}
	return pool[rand.Intn(len(pool))]
}

// spell makes the question of a choice, on a root or, with -1, on one
// drawn.
func (qn *question) spell(h quiz.Host, choice, root int) {
	qn.Question = qn.asks.Spell(h, qn.round(), choice, root)
}

// forget lets go of what belonged to the question before: its answer, and
// its bonus round.
func (qn *question) forget() {
	qn.answered = false
	qn.replays, qn.wasAway = 0, false
	qn.bonus = bonus{}
}

// askAt sets when the question is asked, heard and may be answered. It is
// kept, not worked out once answered: duration is then the length of the
// fasit, also for a question that was read in silence.
func (qn *question) askAt(at float64) {
	qn.askedAt = at
	if qn.silent() {
		// nothing sounds: the notes are read, answered at once, and
		// the shape plays only as the fasit, once answered
		qn.heardAt, qn.unlockAt = at, at
		return
	}
	qn.heardBy(at + qn.duration(qn.Tones))
}

// heardBy sets when the last tone starts, and so when an answer is taken.
func (qn *question) heardBy(at float64) {
	qn.heardAt, qn.unlockAt = at, at+answerPause
}

// thought is how long the player has thought at now: seconds since the last
// tone started.
func (qn *question) thought(now float64) float64 {
	return max(0, now-qn.heardAt)
}

// shape is the shape asked for, by its number in drill.Shapes; -1 when the
// lesson has no such choice.
func (qn *question) shape() int {
	if qn.Choice < 0 || qn.Choice >= len(qn.lesson.Choices) {
		return -1
	}
	return qn.lesson.Choices[qn.Choice]
}

// shapeTones are the tones of the lesson's choice c on this question's root
// and in its inversion: what the answer given would have sounded like.
func (qn *question) shapeTones(c int) []gamut.Tone {
	return qn.asks.Tones(qn.round(), &qn.Question, c)
}

// inOrder returns tones in the order they are played and written.
func (qn *question) inOrder(tones []gamut.Tone) []gamut.Tone {
	return qn.round().InOrder(tones)
}

// ---- the answer ----

// take keeps choice as the answer, -1 for none.
func (qn *question) take(choice int) { qn.answered, qn.chosen = true, choice }

// right reports whether the answer taken is the right one.
func (qn *question) right() bool { return qn.chosen == qn.Choice }

// ---- what the kind does with it (internal/quiz) ----

// round is what the questions are asked with now, for the kinds.
func (qn *question) round() quiz.Round {
	return quiz.Round{Choices: qn.lesson.Choices, Enabled: qn.enabled,
		Style: qn.style, Bass: qn.bass(),
		Inverted: qn.lesson.Inverted, Keys: qn.lesson.Keys,
		Shown: qn.shown(), Answered: qn.answered}
}

// queue has h sound the question from at.
func (qn *question) queue(h quiz.Host, at float64) {
	qn.asks.Ask(h, qn.round(), &qn.Question, at)
}

// label is what the button of choice i says, in h's language, and its key.
// Under a cadence it gives each degree the name of its note in the
// question's key.
func (qn *question) label(h quiz.Host, i int) (text, key string) {
	return qn.asks.Label(h, qn.round(), &qn.Question, i)
}

// answerFor is the choice a key stands for, and whether it means anything
// to the kind asked.
func (qn *question) answerFor(in quiz.Input) (choice int, known bool) {
	return qn.asks.Answer(qn.round(), &qn.Question, in)
}

// compare has h sound the difference between the shape asked and the one
// answered, from at. end is when it has rung out.
func (qn *question) compare(h quiz.Host, at float64) (parts []quiz.Part,
	end float64) {
	qn.Way = nil
	return qn.asks.Compare(h, qn.round(), &qn.Question, qn.chosen, at)
}

// again has h sound the answered question once more, and name it.
func (qn *question) again(h quiz.Host) {
	qn.Way = nil
	qn.asks.Again(h, qn.round(), &qn.Question)
}

// soundRight has h sound what was heard after a right answer, from at, and
// name it if named.
func (qn *question) soundRight(h quiz.Host, named bool, at float64) {
	qn.asks.Right(h, qn.round(), &qn.Question, named, at)
}

// hidden is the tone the bonus round asks the name of, and whether a right
// answer to the question leads to one.
func (qn *question) hidden() (t gamut.Tone, asked bool) {
	return qn.asks.Hidden(qn.round(), &qn.Question)
}
