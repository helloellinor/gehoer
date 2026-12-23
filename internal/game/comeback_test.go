package game

import (
	"fmt"
	"slices"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/run"
)

// comesBackInOrder leaves the game for a minute in a lesson, in Vekeprøve
// and in Spel, and looks at the first frame back: no tone may be overdue,
// a question broken off is asked again from its start, one that was heard
// is not, and Spel's clock goes on as it always has. It needs a window, and
// TestMain runs it on the main thread.
func comesBackInOrder() string {
	g, done, fault := hiddenGame(new(fakePlatform).Platform())
	defer done()
	if fault != "" {
		return fault
	}
	FitScreen()
	seconds := look.Seconds
	defer func() { look.Seconds = seconds }()
	now := 100.0
	look.Seconds = func() float64 { return now }
	frame := func(after float64) {
		now += after
		g.Update()
	}
	until := func(at float64) { // frame by frame, as when played
		for now <= at {
			frame(0.02)
		}
	}

	lesson := -1 // the first of intervals that sound
	for p, prog := range g.Programs {
		if prog.Kind == drill.KindInterval && !prog.Silent &&
			!prog.Step && !prog.KeySigs {
			lesson = p
			break
		}
	}
	if lesson < 0 {
		return "no lesson of intervals"
	}
	modes := []struct {
		name  string
		start func()
	}{
		{"a lesson", func() { g.startLesson(lesson, 0) }},
		{"Vekeprøve", func() {
			g.q.mode = modeReview
			g.q.weeklyTest = run.WeeklyTest{Running: true,
				Shapes: []int{drill.Min3, drill.Perf5}}
			g.askWeeklyTest()
		}},
		{"Spel", g.startBlitz},
	}
	for _, m := range modes {
		m.start()
		tones := len(g.Timeline.Events)
		asked := slices.Clone(g.Timeline.Events)
		if tones < 2 {
			return m.name + ": fewer than two tones to break off"
		}
		// the first has sounded, the second not
		until(g.Timeline.Events[0].At)
		lives := g.q.blitz.Lives
		frame(60)
		if g.q.answered || g.q.blitz.Lives != lives {
			return m.name + ": a question broken off ran out"
		}
		if len(g.Timeline.Events) != tones ||
			g.Timeline.Events[0].At <= now {
			return fmt.Sprintf("%s: %d of %d tones to come",
				m.name, len(g.Timeline.Events), tones)
		}
		if g.q.replays > 0 {
			return m.name + ": counted as listened to again"
		}
		if g.q.heardAt < g.Timeline.Events[tones-1].At {
			return m.name + ": may be answered before it is heard"
		}
		// the same tones, as far apart as before
		for i, e := range g.Timeline.Events {
			gap := e.At - g.Timeline.Events[0].At
			if e.Midi != asked[i].Midi ||
				!near(gap, asked[i].At-asked[0].At) {
				return fmt.Sprintf("%s: asked %v, then %v",
					m.name, asked, g.Timeline.Events)
			}
		}
		// Spel's clock starts over: the whole time from the last tone
		whole := g.Timeline.Events[tones-1].At + answerPause +
			g.q.timeLimit()
		if m.name == "Spel" && !near(g.q.deadline(), whole) {
			return fmt.Sprintf("Spel: runs out at %v, want %v",
				g.q.deadline(), whole)
		}

		// heard to its end, and then away
		until(g.q.unlockAt)
		frame(60)
		if m.name == "Spel" {
			if !g.q.answered || g.q.chosen != -1 {
				return "Spel's clock stood still"
			}
			continue
		}
		if g.q.answered || len(g.Timeline.Events) > 0 {
			return m.name + ": a question heard is asked again"
		}
	}

	// heard in Spel, then played again with the button and broken off: it
	// sounds from its start, but its clock runs on
	g.startBlitz()
	until(g.q.unlockAt)
	runsOut := g.q.deadline()
	g.replayQuestion()
	tones := len(g.Timeline.Events)
	until(g.Timeline.Events[0].At)
	frame(2)
	if g.q.answered || len(g.Timeline.Events) != tones || g.q.replays != 1 {
		return fmt.Sprintf("played again in Spel: answered %v, %d of "+
			"%d tones, %d replays", g.q.answered,
			len(g.Timeline.Events), tones, g.q.replays)
	}
	if g.q.deadline() != runsOut {
		return fmt.Sprintf("played again in Spel: runs out at %v, "+
			"want %v", g.q.deadline(), runsOut)
	}

	// the difference after a wrong answer, broken off
	g.q.weeklyTest = run.WeeklyTest{}
	g.startLesson(lesson, 0)
	g.q.unlockAt = 0
	g.answer((g.q.Choice + 1) % len(g.q.lesson.Choices))
	if len(g.Timeline.Events) == 0 {
		return "a wrong answer played no difference"
	}
	until(g.Timeline.Events[0].At)
	frame(60)
	if len(g.Timeline.Events) > 0 || len(g.Voice.Timed) > 0 {
		return "the difference is still to come, all at once"
	}
	if !g.q.answered || g.Screen != commons.ScreenExercise {
		return "the wrong answer does not stand"
	}
	return ""
}
