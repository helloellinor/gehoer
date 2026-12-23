package game

import (
	"math/rand"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
	"gehoer/internal/run"
)

// bass reports whether the exercise is written in the bass clef. The tone
// ladder has a clef of its own (ladder.Question).
func (g *Game) bass() bool {
	if g.mode == modeReview {
		return g.reviewBass // the clef of the card asked
	}
	if g.mode == modeBlitz {
		return g.blitz.Bass // drawn for each question
	}
	return g.program >= 0 && g.Programs[g.program].Bass
}

// shift is how far the tones are moved down for the clef in use.
func (g *Game) shift() int {
	if g.bass() {
		return gamut.BassShift
	}
	return 0
}

// pos is a tone's place on the staff in the clef in use.
func (g *Game) pos(diatonic int) int {
	return gamut.StaffPos(diatonic + g.shift())
}

func (g *Game) shapeOf(choice int) drill.Shape {
	return drill.Shapes[g.kind][g.lesson.Choices[choice]]
}

// newQuestion picks a random enabled choice and a random natural root.
func (g *Game) newQuestion() {
	if g.mode == modeBlitz {
		g.style = run.BlitzStyle(g.blitz.Level, g.asked)
		g.blitz.Bass = run.BlitzBass(g.blitz.Level)
	}
	on := 0
	for _, e := range g.enabled {
		if e {
			on++
		}
	}
	var pool []int
	for i, e := range g.enabled {
		// with enough choices, do not ask the same thing twice in a row
		if e && (on < 4 || g.asked == 0 || i != g.q.Choice) {
			pool = append(pool, i)
		}
	}
	if g.mode == modeBlitz {
		// a random root from the first question on, as everywhere else. C
		// is only for the example of a new interval (blitz.go, «Nytt: …»),
		// never for the questions: that was what was meant, and C all
		// through the ladder made the root C nearly every time (Sak 30,
		// 2026-12-10)
		g.askOn(g.blitz.Pick(pool, g.lesson.Choices, g.total), -1)
		return
	}
	g.ask(pool[rand.Intn(len(pool))])
}

// shapeTones are the tones of the lesson's choice c on this question's root
// and in its inversion: what the answer given would have sounded like.
func (g *Game) shapeTones(c int) []gamut.Tone {
	return g.asks.Tones(g.round(), &g.q, c)
}

// round is what the questions are asked with now, for the kinds
// (internal/quiz).
func (g *Game) round() quiz.Round {
	return quiz.Round{Choices: g.lesson.Choices, Enabled: g.enabled,
		Style: g.style, Bass: g.bass(),
		Inverted: g.lesson.Inverted, Keys: g.lesson.Keys}
}

// spell makes the question of a choice, on a root or, with -1, on one
// drawn.
func (g *Game) spell(choice, root int) {
	g.q = g.asks.Spell(g.host(), g.round(), choice, root)
	g.wayNotes = nil
	if g.traits.NoteNames {
		g.nameButtons()
	}
}

// ask builds and plays a question for the given choice on a random natural root.
func (g *Game) ask(choice int) {
	g.askOn(choice, -1)
}

// askOn does the same on a given root (diatonic step); -1 picks one at random.
func (g *Game) askOn(choice, root int) {
	g.spell(choice, root)

	g.answered = false
	g.minorPending = false
	g.asked++
	g.replays = 0
	g.bonus = bonus{}
	g.juice.advanceAt = 0
	// names still to come from the last comparison belong to it
	g.Voice.CancelTimed()
	g.blitz.TimedOut = false
	// the tones never sound under the voice: what he has yet to say (the
	// new level and its words) is said first, then a breath, then the tones
	g.askedAt = look.Seconds()
	if ahead := g.Voice.Ahead(); ahead > 0 {
		g.askedAt += ahead + 0.3
	}
	// kept, not worked out once answered: duration is then the length of
	// the fasit, also for a question that was read in silence
	g.heardAt = g.askedAt + g.duration(g.q.Tones)
	g.unlockAt = g.heardAt + answerPause
	g.StopTones()
	g.compare = nil
	if g.silent() {
		// nothing sounds: the notes are read, answered at once, and
		// the shape plays only as the fasit, once answered
		g.heardAt, g.unlockAt = g.askedAt, g.askedAt
	} else {
		g.queueQuestion(g.askedAt)
		g.heardBySchedule()
	}
}

// heardBySchedule sets when the question is heard, and when it may be
// answered, by the tones as they are queued. They start a little after
// askedAt (queue's lead), so askedAt and the duration alone come too
// early. With nothing queued, a question that is read, the times stay.
func (g *Game) heardBySchedule() {
	if !g.Timeline.Empty() {
		g.heardAt = g.Timeline.End(0)
		g.unlockAt = g.heardAt + answerPause
	}
}

// inOrder returns tones in the order they are played and written.
func (g *Game) inOrder(tones []gamut.Tone) []gamut.Tone {
	if g.style != drill.StyleDown {
		return tones
	}
	n := len(tones)
	out := make([]gamut.Tone, n)
	for i, t := range tones {
		out[n-1-i] = t
	}
	return out
}

func (g *Game) order() []gamut.Tone { return g.inOrder(g.q.Tones) }
