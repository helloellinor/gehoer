package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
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
		g.drawArrange()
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

	g.drawStaff()
	if g.circle() {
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
	g.drawPiano() // it lies over the buttons
	g.drawBonusFrame(now)
}

// drawAnswers draws the answer buttons: once answered the right one green
// and a wrong one red, and pale those that are switched off or cannot be
// pressed yet. While the difference is played, the notes on the staff glow
// as they sound (glowNotes); the answers have no rings of their own.
func (g *Game) drawAnswers(now float64) {
	locked := !g.answered && now < g.unlockAt
	for i, b := range g.buttons {
		fill, ink := look.ButtonFill, look.Ink
		switch {
		case g.answered && i == g.q.Choice:
			fill, ink = look.Right, look.OnRight
			if g.chosen == i && g.mode != modeListen {
				f := effects.Swell(now-g.juice.rightAt, 0.12)
				b.Rect = effects.Grow(b.Rect, f)
			}
		case g.answered && i == g.chosen:
			fill, ink = look.Wrong, look.OnWrong
		case !g.enabled[i]:
			fill, ink = look.OffFill, look.Faint
		case locked:
			ink = look.Muted
		}
		live := g.mode == modeListen || g.editing ||
			(!g.answered && !locked && g.enabled[i])
		control.Draw(g, b, fill, ink, live)
	}
}

// drawControls draws the buttons under the answers: to hear it again, to go
// on, and in free practice how the tones are played. The first two say what
// they do now.
func (g *Game) drawControls() {
	replay, next, mode := g.controlButtons()
	if g.mode == modeListen {
		replay.Label = "Pause"
		if g.paused {
			replay.Label = "Hald fram"
		}
		control.Draw(g, replay, look.ButtonFill, look.Ink, true)
		control.Draw(g, next, look.ButtonFill, look.Ink, true)
		return
	}

	switch {
	case g.missed():
		// after a wrong answer: the difference again, yellow and named
		replay.Label = "Høyr skilnaden"
		control.Draw(g, replay, look.Star, look.OnStar, true)
	case g.mayReplay():
		control.Draw(g, replay, look.ButtonFill, look.Ink, true)
	default:
		control.Draw(g, replay, look.OffFill, look.Faint, false)
	}

	switch {
	case !g.answered:
		// it cannot be pressed yet, and keeps its own name
	case g.bonus.state == bonusPending:
		next.Label = "Hopp over bonus"
	case g.mode == modeBlitz && g.blitz.Lives <= 0:
		next.Label = "Avslutt spelet" // the next press ends the run
	case g.lastQuestion():
		next.Label = "Sjå resultatet"
	}
	if g.answered {
		control.Draw(g, next, look.MainFill, look.OnMain, true)
	} else {
		control.Draw(g, next, look.OffFill, look.Faint, false)
	}

	if g.mode == modeFree {
		mode.Label = g.styleLabel()
		control.Draw(g, mode, look.ButtonFill, look.Ink, true)
	}
}

// exerciseTitle is the title over the exercise: the lesson's, or in the
// game its level.
func (g *Game) exerciseTitle() string {
	if g.mode == modeBlitz {
		return fmt.Sprintf("Nivå %d", g.blitz.Level+1)
	}
	return g.lessonTitle()
}

// listenBubbleWidth is the room the «Lytt» frame before the title
// (listenBubble) takes, with the gap after it.
func (g *Game) listenBubbleWidth(f rl.Font, size float32) float32 {
	_, _, w, _ := g.listenBubbleSize(f, size)
	return w + g.CapHeight(f, size)*0.5
}

// labelSize is the text size of the typed tone name.
const labelSize = 28

// drawLabel writes a tone name in the foot of the band, under the staff and
// under the lowest ledger line a note can need, so nothing but notes stands
// on the staff.
func (g *core) drawLabel(word string, band rl.Rectangle, color rl.Color) {
	if word == "" {
		return
	}
	g.TextCentered(word, band.X+band.Width/2, band.Y+band.Height-labelSize-12, labelSize, color)
}

func (g *Game) drawReviewDone() {
	if g.board.Played() {
		g.drawBoard()
		return
	}
	if look.Touch {
		back := g.BackButton()
		back.OnPanel = false // here it lies on the page itself
		control.Draw(g, back, look.ButtonFill, look.Ink, true)
	}
	if g.Cards.Count() == 0 {
		g.TextCentered("Ingen kort enno", look.ScreenWidth/2, 280, 40, look.Ink)
		g.TextCentered("Kvart intervall, kvar akkord og kvar skala du møter i ein leksjon, blir eit kort her.", look.ScreenWidth/2, 350, 22, look.Muted)
		return
	}
	g.TextCentered("Ferdig for no", look.ScreenWidth/2, 260, 40, look.Ink)
	if g.total > 0 {
		// the words turned before the numbers go in: «av» is «of» here
		done := fmt.Sprintf(g.Tr("%d av %d rette i denne økta."),
			g.right, g.total)
		g.TextCentered(done, look.ScreenWidth/2, 330, 26, look.Ink)
	}
	if soonest, ok := g.Cards.Soonest(); ok {
		g.TextCentered("Neste kort er klart "+drill.InWords(soonest)+".", look.ScreenWidth/2, 380, 22, look.Muted)
	}
}

// drawBonusFrame lights the piano in gold during the bonus round: that is
// where the hidden tone is played.
func (g *Game) drawBonusFrame(now float64) {
	if g.bonus.state != bonusPending || g.juice.starWon {
		return // once a star is won in a run, the bonus is known: no hint
	}
	// round what is drawn of the piano, the same gap on every side
	p := piano.Drawn(g.pianoRect())
	pulse := float32(0.5 + 0.5*math.Sin(now*4))
	// the gap as small as the screen's edge needs, where the piano comes
	// near it (lying down it reaches almost to the bottom): the frame, its
	// line drawn outside it, is never cut off
	const thick = layout.BonusFrameThick
	gap := float32(layout.BonusFrameGap)
	if room := look.ScreenHeight - (p.Y + p.Height) - thick - 1; room < gap {
		gap = max(3, room)
	}
	r := rl.NewRectangle(p.X-gap, p.Y-gap, p.Width+2*gap, p.Height+2*gap)
	c := look.Star
	c.A = uint8(150 + 100*pulse)
	rl.DrawRectangleRoundedLinesEx(r, 0.08, 8, thick-2+2*pulse, c)
}
