package game

import (
	"fmt"
	"time"

	"gehoer/internal/drill"
)

// The reminder: once a day, at the time the player usually plays, the
// phone says so, even with Gehør closed. Android gives Platform.Remind;
// it sets an alarm for the time, or takes it away when the time is zero.
// The alarm rings once: the next is set when the game runs again, so a
// player who stays away hears from it once, not every day.
//
// Until 2026-12-18 it rang when the soonest card fell due, which could
// be any hour of the night, and always said the same. Now it rings at
// the time of day the player began today (a habit grows round a steady
// cue: Lally et al. 2010), only in waking hours, not on a day already
// played, and its words change from day to day (a text sent again and
// again loses its pull: Yancey & Settles 2020).
// docs/learning-loop-research.md, recommendation 3. To go back, set
// remindUsualTime to false.

// remindUsualTime: the reminder rings at the player's time of day; false
// is the old reminder, when the soonest card falls due.
const remindUsualTime = true

// remindQuiet is how long the reminder keeps still after playing, so it
// does not come while the cards are fresh in the ear.
const remindQuiet = 30 * time.Minute

// The waking hours the reminder keeps to.
const (
	remindEarliest = 8  // o'clock
	remindLatest   = 21 // o'clock
)

// scheduleReminder sets the reminder, or takes it away when there are
// no cards or it is turned off. A platform with no reminder is not
// asked.
func (g *core) scheduleReminder() {
	if platform.Remind == nil {
		return
	}
	if g.cards.Count() == 0 || g.progress.RemindOff {
		platform.Remind(time.Time{}, "", "")
		return
	}
	now := drill.Now()
	if !remindUsualTime {
		soonest, _ := g.cards.Soonest()
		platform.Remind(later(soonest, now.Add(remindQuiet)), "Gehør",
			g.Tr("Det er tid for gjentaking."))
		return
	}
	began := g.dayBegan
	if began.IsZero() || began.Format("2006-01-02") != drill.Today() {
		began = now // not played today yet: the time it is opened
	}
	at := remindAt(now, began, g.progress.PlayedToday())
	platform.Remind(at, "Gehør", g.reminderText(at))
}

// later is the later of a and b.
func later(a, b time.Time) time.Time {
	if a.Before(b) {
		return b
	}
	return a
}

// remindAt is when the reminder rings: at began's time of day, held
// inside the waking hours; tomorrow when today's play is done, else the
// next such time at least remindQuiet from now.
func remindAt(now, began time.Time, playedToday bool) time.Time {
	h, m := began.Hour(), began.Minute()
	switch {
	case h < remindEarliest:
		h, m = remindEarliest, 0
	case h >= remindLatest:
		h, m = remindLatest, 0
	}
	y, mo, d := now.Date()
	at := time.Date(y, mo, d, h, m, 0, 0, now.Location())
	if playedToday || at.Before(now.Add(remindQuiet)) {
		at = at.AddDate(0, 0, 1)
	}
	return at
}

// reminderText is what the reminder says at, one of a few, taken in
// turn by the day: of the streak, of the cards due, or a plain call.
func (g *core) reminderText(at time.Time) string {
	texts := []string{g.Tr("Ein liten runde med øyret?")}
	if g.cards.DueCount(at) > 0 {
		texts = append(texts, g.Tr("Det er tid for gjentaking."))
	}
	// the streak is said only while it lives: kept the day before at
	// (StreakDays is not set to 0 until the next answer finds it broken)
	eve := at.AddDate(0, 0, -1).Format("2006-01-02")
	alive := g.progress.StreakLast == eve
	if n := g.progress.StreakDays; n >= 2 && alive {
		texts = append(texts, fmt.Sprintf(
			g.Tr("%d dagar på rad. Ein runde i dag òg?"), n))
	}
	return texts[at.YearDay()%len(texts)]
}
