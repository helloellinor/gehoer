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

// daysBetween counts the days from a to b, both written as the
// progress writes days; 0 when either cannot be read.
func daysBetween(a, b string) int {
	ta, errA := time.Parse(time.DateOnly, a)
	tb, errB := time.Parse(time.DateOnly, b)
	if errA != nil || errB != nil {
		return 0
	}
	return int(tb.Sub(ta).Hours()/24 + 0.5)
}
