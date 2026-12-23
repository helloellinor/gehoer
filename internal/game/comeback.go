package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/look"
)

// awayAfter is how long the game is without a frame, in seconds, before
// the player is taken to have been away.
const awayAfter = 1.0

// comeBack puts the sound in order when the player has been away: on
// Android in another app, in the browser in another tab. No frame comes
// meanwhile, but the clock goes on. So all that was to sound is overdue on
// the first frame back, and would sound at once, on top of each other.
//
//   - A question broken off is asked again from its start. It is not
//     counted as listened to again: the player did not ask for it.
//   - What followed an answer, as the difference after a wrong one, is
//     left out. It is there to be asked for (Spel av att).
//   - Spel's clock went on, as it always has: a question that was heard
//     before the player left runs out. One broken off gets its whole time,
//     for that is counted from its last tone.
//
// Update calls it first, before anything looks at the time.
func (g *Game) comeBack() {
	now, last := look.Seconds(), g.frameAt
	g.frameAt = now
	if last == 0 || now-last < awayAfter {
		return
	}
	g.rhythmPage.Resume()
	if n := len(g.later); n > 0 {
		overdue := g.later[0].at < now
		if overdue {
			g.later = g.later[:0]
		}
		if overdue && g.Screen == commons.ScreenStep && !g.step.shown {
			g.playStepPair() // tonestige asks with them
		}
	}
	if !g.overdue(now) {
		return
	}
	asked := g.Screen == commons.ScreenExercise && !g.answered
	if !asked {
		g.Player.Stop()
		g.schedule, g.compare = g.schedule[:0], nil
		g.Voice.CancelTimed() // the names of the tones left out
		return
	}
	// not heard to its end yet: the time to answer is still to come. A
	// question played again with the button was heard, and its time runs.
	unheard := last < g.heardAt
	at := now
	if ahead := g.Voice.Ahead(); ahead > 0 {
		at += ahead + 0.3 // never under the voice, as in askOn
	}
	g.Player.Stop()
	g.schedule = g.schedule[:0]
	g.queueQuestion(at)
	if unheard {
		g.heardBySchedule()
	}
}

// overdue tells whether a tone in the schedule should have sounded by now.
func (g *Game) overdue(now float64) bool {
	for _, e := range g.schedule {
		if !e.sent && e.at < now {
			return true
		}
	}
	return false
}
