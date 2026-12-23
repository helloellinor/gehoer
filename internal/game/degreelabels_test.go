package game

import (
	"testing"

	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/localization"
	"gehoer/internal/quiz"
)

// The first question of tonetrinn names its buttons in its own key at
// once, also when no question was asked before it: the frame it comes in
// is drawn before the buttons are laid out again.
func TestFirstDegreeNamesItsKey(t *testing.T) {
	drill.BuildShapes()
	moved := false
	for range 100 { // the key is drawn: more than c among so many
		g := rightGame()
		g.q.setKind(quiz.Asked{Kind: drill.KindDegree})
		g.q.mode = modeLesson
		g.program, g.Programs = 0, []drill.Program{
			{Kind: drill.KindDegree}}
		g.q.lesson = drill.Lesson{Keys: true,
			Choices: []int{0, 1, 2, 3, 4, 5, 6}}
		g.buttons = make([]control.Button, 7)
		g.q.Question = quiz.Question{} // the game just opened

		g.spell(0, -1)
		tonic := g.q.Tones[0]

		moved = moved || tonic.Diatonic != gamut.MiddleC
		want := localization.Capital(g.noteNames(tonic)[0])
		if got := g.buttons[0].Label; got != want {
			t.Fatalf("the tonic's button says %s, want %s", got,
				want)
		}
	}
	if !moved {
		t.Error("the key never moved from c")
	}
}
