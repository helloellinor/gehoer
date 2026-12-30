package game

import (
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/run"
)

// The band over the answer reaches no higher than two ledger lines, and in
// Spel a wrong answer is written beside the right one, from the same root:
// so no answer there is may reach higher than two ledger lines over the
// staff, whichever was asked (quizHost.Roots).
func TestNoAnswerOverTheLedgerLines(t *testing.T) {
	drill.BuildShapes()
	const highest = 12 // two ledger lines over the staff
	for level := run.BlitzWideFrom; level < 12; level++ {
		qn := question{kind: drill.KindInterval, lesson: drill.Lesson{
			Choices: run.BlitzChoices(level)}}
		first, span := run.BlitzRoots(qn.widest(), 0)
		for c := range qn.lesson.Choices {
			steps := qn.shapeOf(c).Steps[0]
			top := gamut.StaffPos(first + span - 1 + steps)
			if top > highest {
				t.Errorf("level %d, answer %d: up to %d", level,
					c, top)
			}
		}
	}
}
