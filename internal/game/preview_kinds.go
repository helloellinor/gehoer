package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
)

// The states cmd/preview draws the lessons in, set up without playing: a
// lesson of each kind, asked or answered, free practice and Lytt.

// PreviewLesson opens the lesson with the longest title, answered right.
func PreviewLesson(g *Game) {
	g.startLesson(0, 8)
	g.q.unlockAt = 0
	g.answer(g.q.Choice)
}

// PreviewFallingWrong is a lesson's falling interval answered wrong:
// yours stands under the right one (Sak 178).
func PreviewFallingWrong(g *Game) {
	PreviewLesson(g)
	g.q.style = drill.StyleDown
	g.askOn(g.q.Choice, 24) // low: ledger lines by the heads (Sak 179)
	PreviewGameWrong(g)
}

// PreviewInversion opens the first lesson of chords in inversion, answered
// right: the bonus asks for the root.
func PreviewInversion(g *Game) {
	for p, pr := range g.Programs {
		if pr.Kind != drill.KindChord {
			continue
		}
		for n, l := range pr.Lessons {
			if l.Inverted {
				g.startLesson(p, n)
				g.q.unlockAt = 0
				g.answer(g.q.Choice)
				return
			}
		}
	}
}

// PreviewBonus opens free practice with the first question answered right, so
// the bonus question shows. For checking the layout without playing.
func PreviewBonus(g *Game) {
	g.startLesson(-1, 0)
	g.q.unlockAt = 0
	g.answer(g.q.Choice)
}

// PreviewWrongKey plays a wrong key in the bonus round.
func PreviewWrongKey(g *Game) {
	g.pianoTap((g.q.hiddenTone().Midi+1)%12, look.Seconds())
}

// PreviewFreeEdit opens free practice editing which answers are in it, one
// of them switched off.
func PreviewFreeEdit(g *Game) {
	g.band.Jump() // in its place at once, as in PreviewCircle
	g.startLesson(-1, 0)
	g.editing = true
	for i := range g.q.enabled {
		if i != g.q.Choice {
			g.q.toggle(i)
			break
		}
	}
}

// PreviewListen opens the first lesson for listening.
func PreviewListen(g *Game) { g.startListen(0, 0) }

// PreviewDegree opens the last degree lesson (the key moving), asked and
// not yet answered; answered, a wrong answer. Kvintsirkel, which is of
// the same kind, has its own (PreviewCircle).
func PreviewDegree(g *Game, answered bool) {
	for p, prog := range g.Programs {
		if prog.Kind == drill.KindDegree && !prog.Circle {
			g.startLesson(p, len(prog.Lessons)-1)
			break
		}
	}
	g.q.unlockAt = 0
	if answered {
		g.answer((g.q.Choice + 1) % len(g.q.lesson.Choices))
	}
}

// PreviewDegreeWay answers the degree lesson right and shows the way home
// at its second tone.
func PreviewDegreeWay(g *Game) {
	PreviewDegree(g, false)
	g.askOn(3, -1) // the 4: three steps down to the 1
	g.q.unlockAt = 0
	g.answer(g.q.Choice)
	if len(g.q.Way) > 1 {
		d := look.Seconds() - g.q.Way[1].At - 0.05
		for i := range g.q.Way {
			g.q.Way[i].At += d
		}
	}
}

// PreviewCircle opens the last circle lesson (the key moving), asked;
// answered, a wrong answer.
func PreviewCircle(g *Game, answered bool) {
	// the staff's band in its place at once, not on its way from where
	// the screen drawn before left it
	g.band.Jump()
	for p, prog := range g.Programs {
		if prog.Circle {
			g.startLesson(p, len(prog.Lessons)-1)
		}
	}
	g.q.unlockAt = 0
	if answered {
		g.answer((g.q.Choice + 1) % len(g.q.lesson.Choices))
	}
}

// PreviewCircleCompare opens a wrong answer on the circle while the
// difference is played: part 0 your key sounds, part 1 the right one.
func PreviewCircleCompare(g *Game, part int) {
	PreviewCircle(g, true)
	g.startCompare()
	now := look.Seconds()
	parts := g.comparison.parts
	parts[0].At, parts[1].At = now-1, now+10
	if part == 1 {
		parts[0].At, parts[1].At = now-20, now-1
	}
	g.comparison.end = now + 20
}

// PreviewCircleSigns opens the first circle lesson that is read.
func PreviewCircleSigns(g *Game) {
	for p, prog := range g.Programs {
		for n := range prog.Lessons {
			if prog.Circle && prog.Signs[n] {
				g.startLesson(p, n)
				g.q.unlockAt = 0
				return
			}
		}
	}
}

// PreviewStep opens the ladder, answered, for a screenshot (cmd/preview).
// Lesson n: 0 in the G clef, 1 in the F clef.
func PreviewStep(g *Game, n int) {
	for p, pr := range g.Programs {
		if pr.Step {
			g.startStep(p, n)
			g.ladderPage.Answer(true)
			return
		}
	}
}

// PreviewKeySig opens lesson n, a question that way, answered or not.
func PreviewKeySig(g *Game, n int, toSign, answered bool) {
	for p, pr := range g.Programs {
		if pr.KeySigs {
			g.startKeySig(p, n)
			q := &g.signaturePage.Question
			q.ToSign = toSign
			if answered {
				g.signaturePage.Answer(q.Place, q.Minor)
			}
			return
		}
	}
}

// PreviewRhythm opens a rhythm lesson of stage st at its step: asked,
// or answered with one stroke out of time. The click stands still.
func PreviewRhythm(g *Game, st, step int, answered bool) {
	for p, prog := range g.Programs {
		if prog.Kind == drill.KindRhythm && prog.Stage == st {
			g.startRhythm(p, step, false)
		}
	}
	g.rhythmPage.Preview(st, answered)
}

// PreviewScaleStepsList opens neste steg's lesson list.
func PreviewScaleStepsList(g *Game) {
	for p, prog := range g.Programs {
		if prog.ScaleSteps {
			g.program = p
		}
	}
	g.Group = 2 // Skalaer
	g.Screen = commons.ScreenProgram
}

// PreviewScaleSteps opens neste steg's lesson n with steps found from the
// tonic up. missed answers the next one wrong; sure has every step known,
// so it is asked from anywhere with the whole keyboard open.
func PreviewScaleSteps(g *Game, n, steps int, missed, sure bool) {
	g.Progress.ScaleSteps = nil
	for p, pr := range g.Programs {
		if pr.ScaleSteps {
			g.startScaleSteps(p, n)
			g.nextstepPage.Preview(steps, missed, sure)
			return
		}
	}
}

// PreviewRhythmCount opens a bar of stage st as it is counted in, just
// after a beat of the count, from 0 (rhythm.Page.PreviewCount).
func PreviewRhythmCount(g *Game, st, beat int) {
	PreviewRhythm(g, st, drill.StepRead, false)
	g.rhythmPage.PreviewCount(st, beat)
}
