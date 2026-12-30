package game

import (
	"fmt"
	"strings"

	"gehoer/internal/control"
	"gehoer/internal/look"
	"gehoer/internal/piano"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// quickTapsAnswer: a finger that comes down on the piano and is up again
// before the next frame has answered, in Neste steg and in an ordinary
// lesson. It needs a window, so TestMain runs it; it returns what went
// wrong, or "".
func quickTapsAnswer() string {
	var taps []control.Tap
	p := new(fakePlatform).Platform()
	p.Taps = func() []control.Tap {
		came := taps
		taps = nil
		return came
	}
	// never down when a frame looks
	p.Finger = func() (at rl.Vector2, down bool) { return }
	g, done, fault := hiddenGame(p)
	defer done()
	if fault != "" {
		return fault
	}
	// along the white keys of the piano in r, over the wood in front of
	// them, from the left, a key at a time and then some, till one has
	// answered
	tapAlong := func(r rl.Rectangle, render func(),
		answered func() bool) bool {
		for i := range 60 {
			FitScreen()
			render()
			scale, o := look.ViewScale()
			x := r.X + r.Width*(float32(i)+0.5)/60
			y := r.Y + r.Height*0.6
			taps = []control.Tap{{At: rl.NewVector2(
				x*scale+o.X, y*scale+o.Y)}}
			control.TapsFrom = 0
			g.Update()
			if answered() {
				return true
			}
		}
		return false
	}

	var faults []string
	steps, notes := false, false
	for i, pr := range g.Programs {
		switch {
		case pr.ScaleSteps && !steps:
			steps = true
			g.startLesson(i, 0)
			page := &g.nextstepPage
			q := &page.Question
			at := q.At
			if !tapAlong(page.PianoDrawn(), page.RenderPiano,
				func() bool { return q.Missed || q.At != at }) {
				faults = append(faults,
					"Neste steg: no quick tap answers")
			}
		case !notes:
			g.startLesson(i, 0)
			if !g.q.traits.PianoAnswers {
				continue
			}
			notes = true
			g.syncChoiceButtons()
			g.renderPiano()
			r := piano.Board{}.Drawn(g.pianoRect())
			if !tapAlong(r, func() {
				g.q.unlockAt = 0 // the question has been heard
				g.renderPiano()
			}, func() bool { return g.q.answered }) {
				faults = append(faults, "an ordinary lesson: "+
					"no quick tap answers")
			}
		}
	}
	if !steps || !notes {
		return fmt.Sprintf("lessons found: Neste steg %v, notes %v",
			steps, notes)
	}
	return strings.Join(faults, "; ")
}
