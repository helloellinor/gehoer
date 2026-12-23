package game

import (
	"fmt"
	"slices"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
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
			g.mode = modeReview
			g.weeklyTest = weeklyTest{running: true,
				shapes: []int{drill.Min3, drill.Perf5}}
			g.askWeeklyTest()
		}},
		{"Spel", g.startBlitz},
	}
	for _, m := range modes {
		m.start()
		tones := len(g.schedule)
		asked := slices.Clone(g.schedule)
		if tones < 2 {
			return m.name + ": fewer than two tones to break off"
		}
		// the first has sounded, the second not
		until(g.schedule[0].at)
		lives := g.blitz.lives
		frame(60)
		if g.answered || g.blitz.lives != lives {
			return m.name + ": a question broken off ran out"
		}
		if len(g.schedule) != tones || g.schedule[0].at <= now {
			return fmt.Sprintf("%s: %d of %d tones to come",
				m.name, len(g.schedule), tones)
		}
		if g.replays > 0 {
			return m.name + ": counted as listened to again"
		}
		if g.heardAt < g.schedule[tones-1].at {
			return m.name + ": may be answered before it is heard"
		}
		// the same tones, as far apart as before
		for i, e := range g.schedule {
			gap := e.at - g.schedule[0].at
			if e.midi != asked[i].midi ||
				!near(gap, asked[i].at-asked[0].at) {
				return fmt.Sprintf("%s: asked %v, then %v",
					m.name, asked, g.schedule)
			}
		}
		// Spel's clock starts over: the whole time from the last tone
		whole := g.schedule[tones-1].at + answerPause + g.timeLimit()
		if m.name == "Spel" && !near(g.deadline(), whole) {
			return fmt.Sprintf("Spel: runs out at %v, want %v",
				g.deadline(), whole)
		}

		// heard to its end, and then away
		until(g.unlockAt)
		frame(60)
		if m.name == "Spel" {
			if !g.blitz.timedOut {
				return "Spel's clock stood still"
			}
			continue
		}
		if g.answered || len(g.schedule) > 0 {
			return m.name + ": a question heard is asked again"
		}
	}

	// heard in Spel, then played again with the button and broken off: it
	// sounds from its start, but its clock runs on
	g.startBlitz()
	until(g.unlockAt)
	runsOut := g.deadline()
	g.replayQuestion()
	tones := len(g.schedule)
	until(g.schedule[0].at)
	frame(2)
	if g.answered || len(g.schedule) != tones || g.replays != 1 {
		return fmt.Sprintf("played again in Spel: answered %v, %d of "+
			"%d tones, %d replays", g.answered, len(g.schedule),
			tones, g.replays)
	}
	if g.deadline() != runsOut {
		return fmt.Sprintf("played again in Spel: runs out at %v, "+
			"want %v", g.deadline(), runsOut)
	}

	// the difference after a wrong answer, broken off
	g.weeklyTest = weeklyTest{}
	g.startLesson(lesson, 0)
	g.unlockAt = 0
	g.answer((g.q.choice + 1) % len(g.lesson.Choices))
	if len(g.schedule) == 0 {
		return "a wrong answer played no difference"
	}
	until(g.schedule[0].at)
	frame(60)
	if len(g.schedule) > 0 || len(g.Voice.Timed) > 0 {
		return "the difference is still to come, all at once"
	}
	if !g.answered || g.Screen != commons.ScreenExercise {
		return "the wrong answer does not stand"
	}
	return ""
}
