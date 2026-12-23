package game

import (
	"gehoer/internal/drill"
	"gehoer/internal/look"
)

// The states cmd/preview draws the lessons in, set up without playing: a
// lesson of each kind, asked or answered, free practice and Lytt.

// PreviewLesson opens the lesson with the longest title, answered right.
func (g *Game) PreviewLesson() {
	g.startLesson(0, 8)
	g.unlockAt = 0
	g.answer(g.q.Choice)
}

// PreviewFallingWrong is a lesson's falling interval answered wrong:
// yours stands under the right one (Sak 178).
func (g *Game) PreviewFallingWrong() {
	g.PreviewLesson()
	g.style = drill.StyleDown
	g.askOn(g.q.Choice, 24) // low: ledger lines by the heads (Sak 179)
	g.PreviewGameWrong()
}

// PreviewInversion opens the first lesson of chords in inversion, answered
// right: the bonus asks for the root.
func (g *Game) PreviewInversion() {
	for p, pr := range g.Programs {
		if pr.Kind != drill.KindChord {
			continue
		}
		for n, l := range pr.Lessons {
			if l.Inverted {
				g.startLesson(p, n)
				g.unlockAt = 0
				g.answer(g.q.Choice)
				return
			}
		}
	}
}

// PreviewBonus opens free practice with the first question answered right, so
// the bonus question shows. For checking the layout without playing.
func (g *Game) PreviewBonus() {
	g.startLesson(-1, 0)
	g.unlockAt = 0
	g.answer(g.q.Choice)
}

// PreviewWrongKey plays a wrong key in the bonus round.
func (g *Game) PreviewWrongKey() {
	g.pianoTap((g.hiddenTone().Midi+1)%12, look.Seconds())
	g.bonus.namedAt = look.Seconds() - 1 // as when he has said the name
}

// PreviewFreeEdit opens free practice editing which answers are in it, one
// of them switched off.
func (g *Game) PreviewFreeEdit() {
	g.startLesson(-1, 0)
	g.editing = true
	for i := range g.enabled {
		if i != g.q.Choice {
			g.toggle(i)
			break
		}
	}
}

// PreviewListen opens the first lesson for listening.
func (g *Game) PreviewListen() { g.startListen(0, 0) }

// PreviewDegree opens the last degree lesson (the key moving), asked and
// not yet answered; answered, a wrong answer. Kvintsirkel, which is of
// the same kind, has its own (PreviewCircle).
func (g *Game) PreviewDegree(answered bool) {
	for p, prog := range g.Programs {
		if prog.Kind == drill.KindDegree && !prog.Circle {
			g.startLesson(p, len(prog.Lessons)-1)
			break
		}
	}
	g.unlockAt = 0
	if answered {
		g.answer((g.q.Choice + 1) % len(g.lesson.Choices))
	}
}

// PreviewDegreeWay answers the degree lesson right and shows the way home
// at its second tone.
func (g *Game) PreviewDegreeWay() {
	g.PreviewDegree(false)
	g.askOn(3, -1) // the 4: three steps down to the 1
	g.unlockAt = 0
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
func (g *Game) PreviewCircle(answered bool) {
	// the staff's band in its place at once, not on its way from where
	// the screen drawn before left it: from this far off it does not
	// slide (slideBand)
	g.bandL, g.bandR = -1e4, -1e4
	for p, prog := range g.Programs {
		if prog.Circle {
			g.startLesson(p, len(prog.Lessons)-1)
		}
	}
	g.unlockAt = 0
	if answered {
		g.answer((g.q.Choice + 1) % len(g.lesson.Choices))
	}
}

// PreviewCircleCompare opens a wrong answer on the circle while the
// difference is played: part 0 your key sounds, part 1 the right one.
func (g *Game) PreviewCircleCompare(part int) {
	g.PreviewCircle(true)
	g.startCompare()
	now := look.Seconds()
	g.compare[0].At, g.compare[1].At = now-1, now+10
	if part == 1 {
		g.compare[0].At, g.compare[1].At = now-20, now-1
	}
	g.compareEnd = now + 20
}

// PreviewCircleSigns opens the first circle lesson that is read.
func (g *Game) PreviewCircleSigns() {
	for p, prog := range g.Programs {
		for n := range prog.Lessons {
			if prog.Circle && prog.Signs[n] {
				g.startLesson(p, n)
				g.unlockAt = 0
				return
			}
		}
	}
}

// PreviewStep opens the ladder, answered, for a screenshot (cmd/preview).
// Lesson n: 0 in the G clef, 1 in the F clef.
func (g *Game) PreviewStep(n int) {
	for p, pr := range g.Programs {
		if pr.Step {
			g.startStep(p, n)
			g.ladderPage.Answer(true)
			return
		}
	}
}

// PreviewKeySig opens lesson n, a question that way, answered or not.
func (g *Game) PreviewKeySig(n int, toSign, answered bool) {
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
func (g *Game) PreviewRhythm(st, step int, answered bool) {
	for p, prog := range g.Programs {
		if prog.Kind == drill.KindRhythm && prog.Stage == st {
			g.startRhythm(p, step, false)
		}
	}
	g.rhythmPage.Preview(st, answered)
}
