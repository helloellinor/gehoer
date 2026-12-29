package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/look"
)

// How the game asks a question: it is drawn and spelled (question.go), the
// last one is forgotten, and it sounds.

// newQuestion asks a random enabled choice, on a random root. So too in
// Spel, from the first question on. C is only for the example of a new
// interval (blitz.go, «Nytt: …»), never for the questions: that was what
// was meant, and C all through the ladder made the root C nearly every
// time (Sak 30, 2026-12-10).
func (g *Game) newQuestion() { g.ask(g.q.draw(g.asked, g.total)) }

// ask asks for a choice, on a root drawn: spelled, the last one forgotten,
// and sounded.
func (g *Game) ask(choice int) {
	g.askOn(choice, -1)
}

// askOn does the same on a root given, counted in letters; -1 draws one.
func (g *Game) askOn(choice, root int) {
	g.spell(choice, root)
	g.forget()
	g.sound()
	g.readyVoice()
}

// spell makes the question, and names the buttons by it when its key
// decides their names.
func (g *Game) spell(choice, root int) {
	g.q.spell(g.host(), choice, root)
	if g.q.traits.NoteNames {
		g.nameButtons()
	}
}

// forget lets go of what belonged to the question before: its answer, its
// bonus round and the names still to be said.
func (g *Game) forget() {
	g.q.forget()
	g.minorPending = false
	g.asked++
	g.juice.advanceAt = 0
	// names still to come from the last comparison belong to it
	g.Voice.CancelTimed()
}

// sound sounds the question, or shows it when it is read, and sets when
// it is asked, heard and may be answered.
func (g *Game) sound() {
	// the tones never sound under the voice: what he has yet to say (the
	// new level and its words) is said first, then a breath, then the tones
	at := look.Seconds()
	if ahead := g.Voice.Ahead(); ahead > 0 {
		at += ahead + 0.3
	}
	g.q.askAt(at)
	g.stopPlaying()
	if !g.q.silent() {
		g.q.queue(g.host(), at)
		g.heardBySchedule()
	}
}

// asking reports whether a question stands open on the screen.
func (g *Game) asking() bool {
	return g.Screen == commons.ScreenExercise && !g.q.answered
}

// askAgain asks the question from its start, when the player comes back
// now, and the frame before they left was at last (comeback.go).
func (g *Game) askAgain(now, last float64) {
	// not heard to its end yet: the time to answer is still to come. A
	// question played again with the button was heard, and its time runs.
	unheard := last < g.q.heardAt
	at := now
	if ahead := g.Voice.Ahead(); ahead > 0 {
		at += ahead + 0.3 // never under the voice, as in askOn
	}
	g.StopTones()
	g.q.queue(g.host(), at)
	if unheard {
		g.heardBySchedule()
	}
}

// heardBySchedule sets when the question is heard, and when it may be
// answered, by the tones as they are queued. They start a little after
// askedAt (the lead in quiz), so askedAt and the duration alone come too
// early. With nothing queued, a question that is read, the times stay.
func (g *Game) heardBySchedule() {
	if !g.Timeline.Empty() {
		g.q.heardBy(g.Timeline.End(0))
	}
}
