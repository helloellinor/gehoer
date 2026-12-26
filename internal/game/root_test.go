package game

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
	"gehoer/internal/run"
)

// Both logs keep the root of an inverted chord, where its lowest tone is
// another; the tones are logged as they sounded.
func TestInvertedChordLogsItsRoot(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	drill.BuildShapes()
	const root = gamut.MiddleC
	major := drill.Shapes[drill.KindChord][0]
	upright, _ := gamut.Spell(major, root)
	for inv, midi := range [][]int{
		{60, 64, 67}, {64, 67, 72}, {67, 72, 76},
	} {
		g := rightGame()
		g.Cards = drill.LoadCards()
		g.q.setKind(quiz.Asked{Kind: drill.KindChord})
		g.q.lesson = drill.Lesson{Choices: []int{0}, Inverted: true}
		g.q.enabled = []bool{true}
		g.q.Question = quiz.Question{Root: root, Inversion: inv,
			Tones: upright}
		if inv > 0 {
			g.q.Tones = gamut.Invert(upright, inv)
		}
		os.Remove(g.Cards.LogPath)
		g.q.take(0) // as answer does
		g.record()

		data, err := os.ReadFile(g.Cards.LogPath)
		if err != nil {
			t.Fatal(err)
		}
		var got drill.AnswerRecord
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if got.Root != root || !slices.Equal(got.Midi, midi) {
			t.Errorf("inversion %d: root %d, tones %v, "+
				"want %d, %v", inv, got.Root, got.Midi, root,
				midi)
		}
		if inv == 0 || look.Touch {
			// no bonus round to log; and the phone's star is
			// placed by the fonts, which need a window
			continue
		}
		bonusLog := filepath.Join(filepath.Dir(g.Cards.LogPath),
			"bonus.jsonl")
		os.Remove(bonusLog)
		g.q.bonus = bonus{Bonus: run.NewBonus([]string{"c"}, 0, 0)}
		g.sendBonus(0)
		if data, err = os.ReadFile(bonusLog); err != nil {
			t.Fatal(err)
		}
		var named drill.BonusRecord
		if err := json.Unmarshal(data, &named); err != nil {
			t.Fatal(err)
		}
		if named.Root != root {
			t.Errorf("inversion %d: root %d in the bonus log, "+
				"want %d", inv, named.Root, root)
		}
	}
}
