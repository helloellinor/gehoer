package drill

// The player's day. The streak, the daily goal, the cards and the
// statistics all count in days, and a day turns at midnight on the
// player's own clock.
//
// Go does not know that clock everywhere. In the browser and on Android
// its time.Local is UTC, and in Norway the day then turned at 01:00 in
// winter and 02:00 in summer. On the Mac Go reads the zone once, at the
// start, and misses a journey. So the platform is asked instead
// (UTCOffset), for the moment in question: the answer is another in
// July than in January, and another after a flight.
//
// Every date in the game comes from here. Never use time.Local or
// time.Time.Local for one.

import "time"

// UTCOffset tells how many seconds the player's clock is ahead of UTC
// at t: 3600 in Norway in winter, negative in America. game.New sets it
// from the platform's (game.Platform). Nil is Go's own time.Local.
var UTCOffset func(t time.Time) int

// Now is the date and time the cards, the logs and the days are kept
// by, on the player's clock. cmd/preview stops it, so the statistics
// come out the same.
var Now = func() time.Time { return Local(time.Now()) }

// Local is the moment t as the player's clock shows it.
func Local(t time.Time) time.Time {
	if UTCOffset == nil {
		return t.Local()
	}
	return t.In(time.FixedZone("", UTCOffset(t)))
}

// At is the moment the player's clock shows this date and time. A day
// past the end of the month is one in the next, as in time.Date.
//
// Local gives a time the offset of its own moment only, so adding a day
// to it is an hour wrong when summer time begins or ends in between.
// Use At for a time on another day.
func At(year int, month time.Month, day, hour, minute int) time.Time {
	if UTCOffset == nil {
		return time.Date(year, month, day, hour, minute, 0, 0,
			time.Local)
	}
	// the clock's figures read as UTC are at most some hours off, and
	// the offset there is nearly always the right one; asked once more
	// at the moment it gives, it is right on the days it changes too
	figures := time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
	ahead := func(t time.Time) time.Duration {
		return time.Duration(UTCOffset(t)) * time.Second
	}
	guess := figures.Add(-ahead(figures))
	return Local(figures.Add(-ahead(guess)))
}

// DayOf is the date of t on the player's clock, as the progress writes
// it: YYYY-MM-DD. Dates written so can be compared as text.
func DayOf(t time.Time) string { return Local(t).Format(time.DateOnly) }

// Today is the date as the progress writes it.
func Today() string { return Now().Format(time.DateOnly) }

// dayAfter is the date n days after d, before it when n is negative;
// "" when d cannot be read.
func dayAfter(d string, n int) string {
	t, err := time.Parse(time.DateOnly, d)
	if err != nil {
		return ""
	}
	return t.AddDate(0, 0, n).Format(time.DateOnly)
}

func dayBefore(d string) string { return dayAfter(d, -1) }

// DayBegan is when today's first answer was given, by the player's own
// clock; zero when none was. The reminder rings at that time of day
// (internal/game/reminder.go). answers are the log's, oldest first.
func DayBegan(answers []AnswerRecord) time.Time {
	today := DayOf(Now())
	for _, r := range answers {
		if DayOf(r.Time) == today {
			return Local(r.Time)
		}
	}
	return time.Time{}
}

// LastRight is when the last right answers were given, by each clock,
// for the streak (Progress.RightAt). answers are the log's, oldest
// first.
func LastRight(answers []AnswerRecord) (last []time.Time) {
	for _, r := range answers {
		if r.Right() {
			last = LastByClock(last, r.Time)
		}
	}
	return last
}

// LastByClock adds a later answer to the last ones given by each clock,
// a clock being its offset. Those more than three days older are left
// out: by no clock on earth can a streak go on from them.
//
// One is not enough. A player with two devices, one gone by UTC and one
// by the player's own clock, may have kept the streak by the one and
// not by the other.
//
// The slice is a new one, since a Progress may be copied.
func LastByClock(answers []time.Time, t time.Time) []time.Time {
	_, offset := t.Zone()
	last := make([]time.Time, 0, 1)
	for _, old := range answers {
		_, o := old.Zone()
		if o != offset && t.Sub(old) <= 3*24*time.Hour {
			last = append(last, old)
		}
	}
	return append(last, t)
}

// NoDayMissed reports whether a streak goes on from an answer to now,
// though the dates may lie more than a day apart. last is the date the
// streak was last kept, and answer the time of the last right answer;
// both times have the offset of the clock they were read from. Two
// things say that it goes on:
//
//   - the answer was given yesterday, whatever date it got: half past
//     midnight on Tuesday in Norway was Monday in UTC;
//   - on the clock of the answer no day has gone by. Flying from New
//     York on Monday evening, the player lands in Auckland on
//     Wednesday, and had no Tuesday to play on.
//
// The game asks it when a day begins (RollDay), and the server when it
// joins the answers of two devices (cmd/server/mergestreak.go).
func NoDayMissed(last string, answer, now time.Time) bool {
	here := now.Format(time.DateOnly)
	given := answer.In(now.Location()).Format(time.DateOnly)
	if given >= dayBefore(here) {
		return true
	}
	there := now.In(answer.Location()).Format(time.DateOnly)
	return last >= dayBefore(there)
}

// daysBetween counts the days from a to b, both written as the
// progress writes days: below 0 when b is the earlier, 0 when either
// cannot be read. Dates alone are read as UTC, where every day is 24
// hours; by the player's clock two of them a year are not.
func daysBetween(a, b string) int {
	ta, errA := time.Parse(time.DateOnly, a)
	tb, errB := time.Parse(time.DateOnly, b)
	if errA != nil || errB != nil {
		return 0
	}
	return int(tb.Sub(ta) / (24 * time.Hour))
}
