package game

import (
	"fmt"
	"os"
	"time"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/praise"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// weeklyTestTaken: Vekeprøve asks every known interval once and tells
// nothing until the end (no result, no points, no goal), lets a
// question sound three times, and then keeps its score and shows it.
// It needs a window, so TestMain runs it; it returns what went wrong,
// or "".
func weeklyTestTaken() string {
	home, _ := os.MkdirTemp("", "weeklytest")
	defer os.RemoveAll(home)
	oldHome := os.Getenv("HOME")
	wd, _ := os.Getwd()
	os.Setenv("HOME", home) // a progress of its own
	defer os.Setenv("HOME", oldHome)
	os.Chdir("../..") // the assets lie at the project's root
	defer os.Chdir(wd)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(1200, 800, "weeklytest")
	defer rl.CloseWindow()
	FitScreen()
	g := New(new(fakePlatform).Platform())
	rl.SetMasterVolume(0) // tested, not heard: the user may be playing
	if rl.GetMasterVolume() != 0 {
		return "the sound is not muted"
	}
	g.Progress.RollDay()
	g.Progress.StreakLast = drill.Today()

	if g.weeklyTestDue() {
		return "due with no intervals known"
	}
	for _, s := range []int{drill.Perf4, drill.Perf5, drill.Octave} {
		c := drill.Card{Kind: drill.KindInterval, Shape: s}
		g.Cards.Introduce(c)
		g.Cards.Review(c.ID(), fsrs.Easy) // known, and not due
	}
	if !g.weeklyTestDue() || !g.reviewReady() {
		return "not due with three intervals and none taken"
	}

	g.startReview()
	g.startBlitz() // left half way, for Spel
	if g.q.weeklyTest.Running {
		return "a test left half way goes on in Spel"
	}
	g.startReview()
	if !g.q.weeklyTest.Running || g.reviewTotal != 3 {
		return fmt.Sprintf("no test in review: on %v, %d",
			g.q.weeklyTest.Running, g.reviewTotal)
	}
	goal := g.Progress.GoalDone
	for i := 0; i < 3; i++ {
		l := g.q.lesson
		if l.Title != "Vekeprøve" || len(l.Choices) != 3 {
			return fmt.Sprintf("question %d: %q, %d choices", i,
				l.Title, len(l.Choices))
		}
		g.q.replays = run.WeeklyTestPlays - 2
		if !g.q.weeklyTestReplay() {
			return "the second replay refused"
		}
		g.q.replays = run.WeeklyTestPlays - 1
		if g.q.weeklyTestReplay() {
			return "a fourth play allowed"
		}
		g.next() // Neste does not pass a question over
		if g.q.weeklyTest.At != i {
			return "Neste passed a question over"
		}
		g.q.unlockAt = 0
		c := g.q.Choice
		if i == 2 {
			c = (c + 1) % 3 // the last one wrong
		}
		g.answer(c)
		if i < 2 && (len(g.results) != 0 || g.juice.Score != 0 ||
			g.Progress.GoalDone != goal) {
			return fmt.Sprintf("told in the test: %v, %d points, "+
				"goal %d → %d", g.results, g.juice.Score, goal,
				g.Progress.GoalDone)
		}
	}

	if g.Screen != commons.ScreenReviewDone || !g.q.weeklyTest.Done {
		return "no board after the last question"
	}
	if g.right != 2 || g.total != 3 || len(g.results) != 3 {
		return fmt.Sprintf("board: %d of %d, %v", g.right, g.total,
			g.results)
	}
	if n := len(g.Progress.WeeklyTests); n != 1 ||
		g.Progress.WeeklyTests[0].Right != 2 {
		return fmt.Sprintf("kept: %v", g.Progress.WeeklyTests)
	}
	if g.Progress.GoalDone != goal+2 {
		return fmt.Sprintf("goal %d → %d, want +2", goal,
			g.Progress.GoalDone)
	}
	if g.juice.Score != 2*praise.BasePoints {
		return fmt.Sprintf("%d points, want %d", g.juice.Score,
			2*praise.BasePoints)
	}
	if g.weeklyTestDue() {
		return "due again the same day"
	}
	// the missed one comes back: its card due within the hour, though
	// it was graded Easy today; the two right ones are not due
	missed := drill.Card{Kind: drill.KindInterval,
		Shape: g.q.weeklyTest.Shapes[2]}
	soon := drill.Now().Add(time.Hour)
	if c := g.Cards.Cards[missed.ID()]; c.Due.After(soon) {
		return fmt.Sprintf("the missed card is due %v", c.Due)
	}
	if n := g.Cards.DueCount(soon); n != 1 {
		return fmt.Sprintf("%d cards due within the hour, want 1", n)
	}

	// the answers: kept with the score, and shown on a page of their
	// own, the wrong one with what was answered
	kept := g.Progress.WeeklyTests[0].Answers
	if len(kept) != 3 || kept[2].Asked == kept[2].Chosen ||
		kept[0].Asked != kept[0].Chosen {
		return fmt.Sprintf("answers kept: %v", kept)
	}
	if len(g.board.BallButtons()) != 3 || len(g.board.AnswerRows()) != 3 {
		return "no ball or row for every question"
	}
	g.playWeeklyTestAnswer(2) // the wrong one: the difference
	if !g.q.answered || g.compare == nil || len(g.Timeline.Events) == 0 {
		return "a wrong answer's row does not play the difference"
	}
	// and the answers page sends its tones to the sound: each due now
	for i := range g.Timeline.Events {
		g.Timeline.Events[i].At = 0
	}
	g.Screen = commons.ScreenWeeklyTestAnswers
	g.updateWeeklyTestAnswers()
	if len(g.Timeline.Events) != 0 {
		return "the answers page leaves its tones unplayed"
	}
	g.drawWeeklyTestAnswers() // draws without a fault
	return ""
}
