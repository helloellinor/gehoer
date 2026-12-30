package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/piano"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *Game) Draw() {
	look.FollowTheme()
	rl.BeginDrawing()
	rl.ClearBackground(look.Background)
	look.Shake = rl.Vector2{}
	if g.Screen == commons.ScreenExercise {
		look.Shake = g.stage.Offset(look.Seconds())
	}
	// the screen's own part (screens.go)
	look.BeginView()
	pages[g.Screen].draw(g)
	g.stage.Draw(&g.Kit, look.Seconds()) // over the piano too
	if Arranging {
		drawArrange(g)
	}
	if g.intro != nil && g.intro.DrawOver(look.Seconds()) {
		g.intro = nil
	}
	rl.EndMode2D()
	if platform.AfterDraw != nil {
		platform.AfterDraw() // the tools' (platform.go)
	}
	if beforeShow != nil {
		beforeShow() // the Mac, resting: is it still? (loop.go)
	}
	rl.EndDrawing()
}

// beforeShow, when set, is called with the frame drawn, before it is
// shown.
var beforeShow func()

func (g *Game) drawExercise() {
	now := look.Seconds()
	g.drawExerciseFrame(now)

	// the title alone: no line under it (the buttons, the chips and the
	// sound say what there is to do)
	g.drawExerciseHead(now)

	g.staffNow().Draw(g.band)
	if g.q.circle() {
		g.drawCircleBoard()
	}

	// No written feedback: the voice, the colours, the rings and the
	// flashes say it (as decided, 2026-12-07); listening, too, names what
	// it plays in flashes (showShape). Only V on the Mac shows that a
	// minor interval is coming.
	if g.minorPending {
		x, y := g.feedbackSpot()
		g.TextHalo("vesle ...", x, y, 26, look.Muted)
	}

	g.drawTimer(now)
	g.drawAnswers(now)
	g.drawControls()
	// the piano, drawn before the frame, lies over the buttons and runs
	// over their edges
	g.piano.surface.Draw(g.pianoRect())
	g.drawBonusFrame(now)
}

// drawAnswers draws the answer buttons: once answered the right one green
// and a wrong one red, and pale those that are switched off or cannot be
// pressed yet. While the difference is played, the notes on the staff glow
// as they sound (internal/staff); the answers have no rings of their own.
func (g *Game) drawAnswers(now float64) {
	locked := !g.q.answered && now < g.q.unlockAt
	for i, b := range g.buttons {
		fill, ink := look.ButtonFill, look.Ink
		switch {
		case g.q.answered && i == g.q.Choice:
			fill, ink = look.Right, look.OnRight
		case g.q.answered && i == g.q.chosen:
			fill, ink = look.Wrong, look.OnWrong
		case !g.q.enabled[i]:
			fill, ink = look.OffFill, look.Faint
		case locked:
			ink = look.Muted
		}
		live := g.q.mode == modeListen || g.editing ||
			(!g.q.answered && !locked && g.q.enabled[i])
		control.Draw(g, b, fill, ink, live)
	}
}

// drawControls draws the buttons under the answers: to hear it again, to go
// on, and in free practice how the tones are played. The first two say what
// they do now.
func (g *Game) drawControls() {
	replay, next, mode := g.controlButtons()
	if g.q.mode == modeListen {
		replay.Label = "Pause"
		if g.paused {
			replay.Label = "Hald fram"
		}
		control.Draw(g, replay, look.ButtonFill, look.Ink, true)
		control.Draw(g, next, look.ButtonFill, look.Ink, true)
		return
	}

	switch {
	case g.q.missed():
		// after a wrong answer: the difference again, yellow and named
		replay.Label = "Høyr skilnaden"
		control.Draw(g, replay, look.Star, look.OnStar, true)
	case g.q.mayReplay():
		control.Draw(g, replay, look.ButtonFill, look.Ink, true)
	default:
		control.Draw(g, replay, look.OffFill, look.Faint, false)
	}

	switch {
	case !g.q.answered:
		// it cannot be pressed yet, and keeps its own name
	case g.q.bonus.Open():
		next.Label = "Hopp over bonus"
	case g.q.mode == modeBlitz && g.q.blitz.Lives <= 0:
		next.Label = "Avslutt spelet" // the next press ends the run
	case g.lastQuestion():
		next.Label = "Sjå resultatet"
	}
	if g.q.answered {
		control.Draw(g, next, look.MainFill, look.OnMain, true)
	} else {
		control.Draw(g, next, look.OffFill, look.Faint, false)
	}

	if g.q.mode == modeFree {
		mode.Label = g.q.styleLabel()
		control.Draw(g, mode, look.ButtonFill, look.Ink, true)
	}
}

// exerciseTitle is the title over the exercise: the lesson's, or in the
// game its level.
func (g *Game) exerciseTitle() string {
	if g.q.mode == modeBlitz {
		return fmt.Sprintf("Nivå %d", g.q.blitz.Level+1)
	}
	return g.lessonTitle()
}

// drawBonusFrame lights the piano in gold during the bonus round: that is
// where the hidden tone is played.
func (g *Game) drawBonusFrame(now float64) {
	r, shown := g.bonusFrame()
	if !shown {
		return
	}
	pulse := float32(0.5 + 0.5*math.Sin(now*4))
	c := look.Star
	c.A = uint8(150 + 100*pulse)
	rl.DrawRectangleRoundedLinesEx(r, 0.08, 8,
		layout.BonusFrameThick-2+2*pulse, c)
}

// bonusFrame is where the gold frame stands, its line outside it, and
// whether it is shown.
func (g *Game) bonusFrame() (r rl.Rectangle, shown bool) {
	if !g.q.bonus.Open() || g.juice.starWon {
		// once a star is won in a run, the bonus is known: no hint
		return r, false
	}
	// round what is drawn of the piano, the same gap on every side
	p := piano.Drawn(g.pianoRect())
	// the gap as small as the screen's edge needs, where the piano comes
	// near it (lying down it reaches almost to the bottom): the frame, its
	// line drawn outside it, is never cut off
	const thick = layout.BonusFrameThick
	gap := float32(layout.BonusFrameGap)
	if !look.Touch {
		gap = layout.MacFrameGap
	}
	if room := look.ScreenHeight - (p.Y + p.Height) - thick - 1; room < gap {
		gap = max(3, room)
	}
	return rl.NewRectangle(p.X-gap, p.Y-gap, p.Width+2*gap,
		p.Height+2*gap), true
}
