package game

import (
	"encoding/json"
	"os"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/run"
	"gehoer/internal/sound"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// Nothing sounds before a question that is read is answered, so all the
// time from asked to answered is thinking: the log says so, and a right
// answer after more than ten seconds is graded Hard.
func TestThinkingTimeOfReadQuestions(t *testing.T) {
	seconds := look.Seconds
	defer func() { look.Seconds = seconds }()
	drill.BuildShapes()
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

// A question that sounds may be answered once its last tone has begun,
// and the thinking counts from that tone: from the tones as they are
// queued, which begin a little after the question is asked.
func TestHeardWithTheLastTone(t *testing.T) {
	g := rightGame()
	g.q.heardAt, g.q.unlockAt = 100.55, 100.65
	g.heardBySchedule() // nothing queued: read, so nothing to wait for
	if g.q.heardAt != 100.55 || g.q.unlockAt != 100.65 {
		t.Errorf("a question that is read: heard at %.2f, open at "+
			"%.2f, want 100.55 and 100.65",
			g.q.heardAt, g.q.unlockAt)
	}
	g.Timeline.Events = []run.Event{{At: 100.15, Midi: 60},
		{At: 100.7, Midi: 67}}
	g.heardBySchedule()
	if g.q.heardAt != 100.7 || g.q.unlockAt != 100.7+answerPause {
		t.Errorf("last tone at 100.70: heard at %.2f, open at %.2f",
			g.q.heardAt, g.q.unlockAt)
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
	g.openLesson(p, n)
	g.q.mode = modeLesson
	g.setLessonKind(p, n)
	g.q.lesson = g.Programs[p].Lessons[n]
	g.q.style = g.q.lesson.Style
	g.q.enabled = make([]bool, len(g.q.lesson.Choices))
	g.q.enabled[0] = true // its card is made as it is answered
	g.ask(0)

	now += 10.2
	g.q.take(g.q.Choice) // as answer does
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

	card := drill.Card{Kind: g.q.kind, Shape: g.q.lesson.Choices[0],
		Style: g.q.style, Circle: g.q.circle()}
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
