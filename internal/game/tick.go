package game

import (
	"math"

	"gehoer/internal/commons"
	"gehoer/internal/look"
)

// What moves by itself on a screen: the score that rolls up, the band
// that slides to fit its notes, the rank that rises, the sparks that go
// out and the sounds that go with later ones. Each is moved here,
// at the end of Update, and Draw only shows where it stands. So nothing
// goes faster, and nothing is said twice, if a frame is drawn again
// (drawtwice_test.go).

// Tick moves what moves by itself on the screen now shown, by one frame.
// Update does it last, when the screen to be drawn is known; only a tool
// that draws without Update calls it itself, before Draw.
func (g *Game) Tick() {
	switch g.Screen {
	case commons.ScreenExercise:
		g.tickExercise()
	case commons.ScreenGameOver, commons.ScreenResult:
		g.tickBoard()
	case commons.ScreenReviewDone:
		if g.board.Played() {
			g.tickBoard()
		}
	}
	if !look.Touch {
		g.settleStaff()
	}
	g.settleHead()
	g.leaveWords()
	g.keepWordsClear()
	g.keepWordsInRoom()
	g.keepPointsAtScore()
	// last, so what this frame has set off is there
	g.stage.Tick(look.Seconds())
}

// leaveWords takes away the words that flashed on the screen just left: the
// new one has names and buttons where they stood. What this very frame has
// set off belongs to the new one, and stays.
func (g *Game) leaveWords() {
	if g.Screen != g.staged {
		g.staged = g.Screen
		g.stage.ClearBefore(g.frameAt)
	}
}

// settleStaff lays out the Mac's screens with a staff after everything has
// moved, so drawing finds it done: the piano keeps under the band, which
// has just slid.
func (g *Game) settleStaff() {
	switch g.Screen {
	case commons.ScreenExercise, commons.ScreenStep,
		commons.ScreenKeySig:
		g.macLayoutNow()
	}
}

// tickExercise moves the score chip and the staff's band, and puts the
// answers on the circle.
func (g *Game) tickExercise() {
	if Arranging && !look.Touch {
		// the layout tool: the buttons follow what is dragged
		g.buttons = g.choiceButtons()
	}
	if g.q.mode != modeListen { // listening shows no score
		g.rollScore()
		g.tickCombo(look.Seconds())
	}
	g.band.Slide(g.staffNow(), glide(12))
	if g.q.circle() {
		// the answers on their places as the screen is now: when they
		// were laid out, its measures were not yet final
		g.placeCircle(g.buttons)
	}
}

// glide is how much of the way it has left something goes this frame,
// 0 to 1, when it goes a share of speed/60 in a sixtieth of a second.
//
// What is left after two frames is what is left after one, times itself;
// so a power of the time gives the same slide however often the screen
// is drawn: 30, 60 or 120 times a second.
func glide(speed float32) float32 {
	left := 1 - min(1, speed/60)
	frames := float64(look.FrameSeconds()) * 60
	return 1 - float32(math.Pow(float64(left), frames))
}
