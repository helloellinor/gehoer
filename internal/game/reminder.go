package game

import (
	"gehoer/internal/drill"
	"time"
)

// The reminder: when cards are due for gjentaking, the phone says so, even
// with Gehør closed. The Android build sets Remind; it sets an alarm for the
// time, or takes it away when the time is zero.
var Remind = func(at time.Time, title, text string) {}

// remindQuiet is how long the reminder keeps still after playing, so it
// does not come while the cards are fresh in the ear.
const remindQuiet = 30 * time.Minute

// scheduleReminder sets the reminder for when the next card is due, or
// takes it away when there are no cards or it is turned off.
func (g *core) scheduleReminder() {
	soonest, ok := g.cards.Soonest()
	if !ok || g.progress.RemindOff {
		Remind(time.Time{}, "", "")
		return
	}
	at := soonest
	if earliest := drill.Now().Add(remindQuiet); at.Before(earliest) {
		at = earliest
	}
	Remind(at, "Gehør", g.Tr("Det er tid for gjentaking."))
}
