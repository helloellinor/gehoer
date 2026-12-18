package game

// The game's marks for the funnel (Sak 240; internal/funnel): each
// screen as it is opened, and the frames a second over every half
// minute of play. Answers are marked where they are logged (answer).

import (
	"gehoer/internal/funnel"
	"gehoer/internal/look"
)

// screenNames are the screens as the funnel sends them; the server
// turns them into words (cmd/server/funnel.go, screenWords).
var screenNames = [...]string{
	screenHome: "home", screenProgram: "program",
	screenExercise: "exercise", screenResult: "result",
	screenReviewDone: "review_done", screenStats: "stats",
	screenCollection: "collection", screenGameOver: "game_over",
	screenSettings: "settings", screenRhythm: "rhythm",
	screenStep: "step", screenKeySig: "key_sig",
	screenWeeklyTestAnswers: "weekly_test_answers",
}

// fpsSpan is how long the frames are counted for each mark, seconds.
const fpsSpan = 30

// funnelNow is what the funnel has been told so far.
var funnelNow struct {
	told       bool   // a screen has been marked
	shown      screen // the screen last marked
	from, last float64
	frames     int
}

// markFunnel marks a new screen, and the frames a second when a span
// is full. A gap of over half a second (the page was hidden) starts
// the count again, so a hidden page does not count as slow.
func (g *Game) markFunnel() {
	f := &funnelNow
	if !f.told || g.screen != f.shown {
		f.told, f.shown = true, g.screen
		funnel.Mark("screen:"+screenNames[g.screen], 0)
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
