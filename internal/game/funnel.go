package game

// The game's marks for the funnel (Sak 240; internal/funnel): each
// screen as it is opened, and the frames a second over every half
// minute of play. Answers are marked where they are logged (answer).

import (
	"gehoer/internal/commons"
	"gehoer/internal/funnel"
	"gehoer/internal/look"
)

// screenNames are the screens as the funnel sends them; the statistics
// turn them into words (cmd/analyse/dropoff.go, its screenNames).
var screenNames = [...]string{
	commons.ScreenHome: "home", commons.ScreenProgram: "program",
	commons.ScreenExercise: "exercise", commons.ScreenResult: "result",
	commons.ScreenReviewDone: "review_done", commons.ScreenStats: "stats",
	commons.ScreenCollection: "collection", commons.ScreenGameOver: "game_over",
	commons.ScreenSettings: "settings", commons.ScreenRhythm: "rhythm",
	commons.ScreenStep: "step", commons.ScreenKeySig: "key_sig",
	commons.ScreenWeeklyTestAnswers: "weekly_test_answers",
	commons.ScreenScaleSteps:        "scale_steps",
}

// fpsSpan is how long the frames are counted for each mark, seconds.
const fpsSpan = 30

// funnelNow is what the funnel has been told so far.
var funnelNow struct {
	told       bool           // a screen has been marked
	shown      commons.Screen // the screen last marked
	from, last float64
	frames     int
}

// markFunnel marks a new screen, and the frames a second when a span
// is full. A gap of over half a second (the page was hidden) starts
// the count again, so a hidden page does not count as slow.
func (g *Game) markFunnel() {
	f := &funnelNow
	if !f.told || g.Screen != f.shown {
		f.told, f.shown = true, g.Screen
		funnel.Mark("screen:"+screenNames[g.Screen], 0)
	}
	now := look.Seconds()
	switch {
	case f.frames == 0 || now-f.last > 0.5:
		f.from, f.frames = now, 0
	case now-f.from >= fpsSpan:
		funnel.Mark("fps", int(float64(f.frames)/(now-f.from)+0.5))
		f.from, f.frames = now, 0
	}
	f.frames++
	f.last = now
}
