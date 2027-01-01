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
//     left out. It is there to be asked for (Spel av att). The staff shows
//     the difference in silence, from its start (startSilent).
//   - Spel's clock went on, as it always has: a question that was heard
//     before the player left runs out. One broken off gets its whole time,
//     for that is counted from its last tone. If either runs out, it is not
//     remembered as a miss (timeOut).
//
// Update calls it first, before anything looks at the time.
func (g *Game) comeBack() {
	now, last := look.Seconds(), g.frameAt
	g.frameAt = now
	if last == 0 || now-last < awayAfter {
		return
	}
	g.rhythmPage.Resume()
	g.q.wasAway = g.q.wasAway || g.asking()
	if !g.Timeline.Overdue(now) {
		if g.comparison.silentNow(last) {
			g.comparison.startSilent(now) // they went on unseen
		}
		return
	}
	switch g.Screen {
	case commons.ScreenStep:
		g.Timeline.Clear()
		g.ladderPage.Resume() // it asks with its tones
		return
	case commons.ScreenScaleSteps:
		g.Timeline.Clear()
		g.nextstepPage.Resume()
		return
	case commons.ScreenKeySig:
		g.Timeline.Clear() // the scale, after the answer
		return
	}
	if g.asking() {
		g.askAgain(now, last)
		return
	}
	g.stopPlaying()
	g.Voice.CancelTimed() // the names of the tones left out
	if g.q.missed() {
		g.comparison.startSilent(now)
	}
}
