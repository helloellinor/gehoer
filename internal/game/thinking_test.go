package game

import (
	"encoding/json"
	"os"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/sound"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// Nothing sounds before a question that is read is answered, so all the
// time from asked to answered is thinking: the log says so, and a right
// answer after more than ten seconds is graded Hard.
func TestThinkingTimeOfReadQuestions(t *testing.T) {
	seconds := look.Seconds
	defer func() { look.Seconds = seconds }()
	drill.BuildShapes(localization.NewNynorskLocalization("C", "dur"))
	read := 0
	for p, prog := range drill.BuildPrograms() {
		for n, lesson := range prog.Lessons {
			if !prog.Silent && !prog.Signs[n] {
				continue
			}
			read++
			t.Run(prog.ID+" "+lesson.Title, func(t *testing.T) {
				checkThinking(t, p, n)
			})
		}
	}
	if read == 0 {
		t.Fatal("no lesson is read")
	}
}

// checkThinking asks a question of lesson n of program p, and answers
// it right after 10.2 seconds.
func checkThinking(t *testing.T, p, n int) {
	t.Setenv("HOME", t.TempDir())
	now := 100.0
	look.Seconds = func() float64 { return now }
	g := rightGame()
	g.Player = new(sound.Player)
	g.Cards = drill.LoadCards()
	g.Programs = drill.BuildPrograms()
	g.program, g.lessonNo, g.mode = p, n, modeLesson
	g.kind, g.lesson = g.Programs[p].Kind, g.Programs[p].Lessons[n]
	g.style = g.lesson.Style
	g.enabled = make([]bool, len(g.lesson.Choices))
	g.enabled[0] = true // its card is made as it is answered
	g.ask(0)

	now += 10.2
	g.answered, g.chosen = true, g.q.choice // as answer does
	g.record()

	data, err := os.ReadFile(g.Cards.LogPath)
	if err != nil {
		t.Fatal(err)
	}
	var got drill.AnswerRecord
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Millis < 10199 || got.Millis > 10201 {
		t.Errorf("%d ms of thinking logged, want 10200", got.Millis)
	}

	card := drill.Card{Kind: g.kind, Shape: g.lesson.Choices[0],
		Style: g.style, Circle: g.circle()}
	want := drill.LoadCards()
	want.Cards = map[string]fsrs.Card{}
	want.Introduce(card)
	want.Review(card.ID(), fsrs.Hard)
	if g, w := g.Cards.Cards[card.ID()].Difficulty,
		want.Cards[card.ID()].Difficulty; g != w {
		t.Errorf("the card's difficulty is %.2f, want %.2f, as Hard",
			g, w)
	}
}
