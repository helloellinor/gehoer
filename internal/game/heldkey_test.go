package game

import (
	"fmt"
	"strings"

	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/quiz"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// heldKeyStaysSilent: a finger holds a key of the piano, and another taps a
// button and lifts. The frame then follows the first one again, as Android
// tells of them, and its key is not struck once more: with an open question
// that would answer it. Every button under the question is tried, in a
// lesson and in free practice. It needs a window, so TestMain runs it; it
// returns what went wrong, or "".
func heldKeyStaysSilent() string {
	var taps []control.Tap
	var at rl.Vector2 // the followed finger, on the canvas
	fingers := 0
	window := func(p rl.Vector2) rl.Vector2 {
		scale, o := look.ViewScale()
		return rl.NewVector2(p.X*scale+o.X, p.Y*scale+o.Y)
	}
	p := new(fakePlatform).Platform()
	p.Taps = func() []control.Tap {
		came := taps
		taps = nil
		return came
	}
	p.Finger = func() (rl.Vector2, bool) { return window(at), fingers > 0 }
	was := fingersDown
	fingersDown = func() int { return fingers }
	defer func() { fingersDown = was }()
	g, done, fault := hiddenGame(p)
	defer done()
	if fault != "" {
		return fault
	}

	// frame runs one with n fingers down, the followed one at pt, which
	// has just come down there if tapped
	frame := func(pt rl.Vector2, n int, tapped bool) {
		FitScreen()
		g.renderPiano()
		at, fingers = pt, n
		if tapped {
			taps = []control.Tap{{At: window(pt)}}
		}
		control.TapsFrom = 0
		g.Update()
	}
	middle := func(b control.Button) rl.Vector2 {
		return rl.NewVector2(b.Rect.X+b.Rect.Width/2,
			b.Rect.Y+b.Rect.Height/2)
	}
	// two keys that answer the question asked, and where they lie
	answers := func() (keys []rl.Vector2) {
		r := g.pianoRect()
		found := map[int]bool{}
		for i := range 120 {
			pt := rl.NewVector2(r.X+r.Width*(float32(i)+0.5)/120,
				r.Y+r.Height*0.6)
			if !g.pianoTakes(pt) {
				continue
			}
			k := g.piano.keyAt(pt, r)
			c, _ := g.q.answerFor(quiz.Input{
				Midi: g.pianoRange().Lo + k})
			if !found[k] && g.q.canAnswer(c) {
				found[k] = true
				keys = append(keys, pt)
			}
		}
		return keys
	}

	var faults []string
	say := func(format string, args ...any) {
		faults = append(faults, fmt.Sprintf(format, args...))
	}
	// try starts lesson i, holds a key, taps the button which gives, and
	// lifts from it, always with a question open
	try := func(name string, i int, which func() control.Button) {
		g.startLesson(i, 0)
		g.syncChoiceButtons()
		g.q.unlockAt = 0 // the question has been heard
		frame(rl.Vector2{}, 0, false)
		open := g.q
		keys := answers()
		if len(keys) < 2 {
			say("%s: %d keys answer", name, len(keys))
			return
		}
		key, other := keys[0], keys[1]
		if frame(key, 1, true); !g.q.answered {
			say("%s: the key does not answer", name)
		}
		g.settleHead() // the pencil stands in it
		b := which()
		if b.Rect.Width <= 0 {
			say("%s: no such button", name)
			return
		}
		if name != "Neste" { // it works on an answered one alone
			g.q = open
		}
		frame(middle(b), 2, true)
		g.q = open
		if frame(key, 1, false); g.q.answered {
			say("%s: the held key was struck again", name)
		}
		g.q = open
		if frame(other, 1, false); !g.q.answered {
			say("%s: a slide strikes nothing", name)
		}
		g.q = open
		frame(rl.Vector2{}, 0, false)
		if frame(key, 1, true); !g.q.answered {
			say("%s: a second strike does nothing", name)
		}
	}

	lesson := -1
	for i := range g.Programs {
		g.startLesson(i, 0)
		if g.q.traits.PianoAnswers {
			lesson = i
			break
		}
	}
	if lesson < 0 {
		return "no lesson is answered on the piano"
	}
	replay := func() control.Button { b, _, _ := g.controlButtons(); return b }
	next := func() control.Button { _, b, _ := g.controlButtons(); return b }
	mode := func() control.Button { _, _, b := g.controlButtons(); return b }
	try("Høyr att", lesson, replay)
	try("Neste", lesson, next)
	try("an answer", lesson, func() control.Button { return g.buttons[0] })
	for i, group := range g.Groups { // tonetrinn: its keys answer
		if group.Kind == drill.KindDegree && !group.Circle {
			g.Group = i
		}
	}
	try("how the tones are played", -1, mode)
	try("the pencil", -1, g.editButton)
	return strings.Join(faults, "; ")
}
