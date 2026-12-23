package drill

import (
	"testing"
	"time"
	_ "time/tzdata" // the zones, also where the machine has none
)

// player is a made-up player with a clock of their own: a zone, as the
// platform tells of it, and a time.
type player struct {
	t    *testing.T
	zone *time.Location
	now  time.Time
}

// newPlayer puts the made-up clock in place of the machine's for the
// rest of the test.
func newPlayer(t *testing.T) *player {
	t.Helper()
	p := &player{t: t, zone: time.UTC}
	now, offset := Now, UTCOffset
	t.Cleanup(func() { Now, UTCOffset = now, offset })
	UTCOffset = func(at time.Time) int {
		_, ahead := at.In(p.zone).Zone()
		return ahead
	}
	Now = func() time.Time { return Local(p.now) }
	return p
}

// at moves the player to the zone, and sets the clock there.
func (p *player) at(zone, clock string) {
	p.t.Helper()
	loc, err := time.LoadLocation(zone)
	if err != nil {
		p.t.Fatal(err)
	}
	p.zone = loc
	p.now, err = time.ParseInLocation("2006-01-02 15:04", clock, loc)
	if err != nil {
		p.t.Fatal(err)
	}
}

// right gives a right answer, as the game counts it (game.countRight).
func (p *player) right(pr *Progress) {
	pr.RollDay()
	pr.RightAt(Now())
	if !pr.PlayedToday() {
		pr.StreakDays++
		pr.StreakLast = Today()
	}
	pr.GoalDone++
}

// streak checks the streak's days and its last day.
func (p *player) streak(when string, pr *Progress, days int, last string) {
	p.t.Helper()
	if pr.StreakDays != days || pr.StreakLast != last {
		p.t.Errorf("%s: %d days, last %s; want %d, last %s", when,
			pr.StreakDays, pr.StreakLast, days, last)
	}
}

const (
	oslo     = "Europe/Oslo"
	newYork  = "America/New_York"
	auckland = "Pacific/Auckland"
)

// The date is the one on the player's clock: in winter and summer, on
// both sides of midnight and on the nights the clock is moved.
func TestTodayFollowsTheClock(t *testing.T) {
	p := newPlayer(t)
	for _, c := range []struct{ zone, clock, utc string }{
		{oslo, "2026-12-21 23:59", "2026-12-21"},
		{oslo, "2026-12-22 00:30", "2026-12-21"},
		{oslo, "2026-07-02 00:30", "2026-07-01"},
		{oslo, "2026-07-02 01:59", "2026-07-01"},
		{oslo, "2026-03-29 00:30", "2026-03-28"}, // summer time
		{oslo, "2026-03-30 00:30", "2026-03-29"},
		{oslo, "2026-10-25 00:30", "2026-10-24"}, // winter time
		{oslo, "2026-10-26 00:30", "2026-10-25"},
		{newYork, "2026-12-22 20:00", "2026-12-23"},
		{"Asia/Kolkata", "2026-12-22 05:00", "2026-12-21"},
	} {
		p.at(c.zone, c.clock)
		if got := Today(); got != c.clock[:10] {
			t.Errorf("%s in %s: today is %s", c.clock, c.zone, got)
		}
		// or the case tells nothing
		if got := p.now.UTC().Format(time.DateOnly); got != c.utc {
			t.Errorf("%s in %s is %s in UTC", c.clock, c.zone, got)
		}
	}
}

// The game stays open over midnight, and into summer time.
func TestDayTurnsWhileOpen(t *testing.T) {
	p := newPlayer(t)
	pr := &Progress{}
	for _, c := range []struct {
		clock string
		days  int
	}{
		{"2026-03-27 23:50", 1}, {"2026-03-28 00:10", 2},
		{"2026-03-29 00:10", 3}, {"2026-03-29 23:50", 3},
		{"2026-03-30 00:10", 4},
	} {
		p.at(oslo, c.clock)
		p.right(pr)
		p.streak(c.clock, pr, c.days, c.clock[:10])
	}
}

// At gives the clock's own time also over the nights it is moved.
func TestAt(t *testing.T) {
	p := newPlayer(t)
	for _, c := range []struct{ zone, clock string }{
		{oslo, "2026-03-28 18:00"}, {oslo, "2026-03-29 18:00"},
		{oslo, "2026-03-29 01:30"}, {oslo, "2026-03-29 03:30"},
		{oslo, "2026-10-24 18:00"}, {oslo, "2026-10-25 08:00"},
		{newYork, "2026-03-08 08:00"},
		{newYork, "2026-11-01 21:00"},
		{auckland, "2026-04-05 08:00"},
		{auckland, "2026-09-27 08:00"},
	} {
		p.at(c.zone, c.clock)
		y, m, d := p.now.Date()
		got := At(y, m, d, p.now.Hour(), p.now.Minute())
		if !got.Equal(p.now) {
			t.Errorf("%s in %s: got %v", c.clock, c.zone, got)
		}
	}
	p.at(oslo, "2026-12-31 18:00")
	if got := DayOf(At(2026, 12, 32, 8, 0)); got != "2027-01-01" {
		t.Errorf("the day after New Year's Eve: %v", got)
	}
}

// A journey changes the date, never the streak: not to a day already
// played, and not past a day that never came.
func TestStreakTravels(t *testing.T) {
	p := newPlayer(t)
	for _, c := range []struct {
		name            string
		zone, clock     string // the fourth day played here
		toZone, toClock string // and then an answer here
		days            int
	}{
		{"west, back into yesterday", oslo, "2026-12-22 02:00",
			newYork, "2026-12-21 21:00", 4},
		{"west, the day after", oslo, "2026-12-22 12:00",
			newYork, "2026-12-23 09:00", 5},
		{"east, into the next day", newYork, "2026-12-21 20:00",
			oslo, "2026-12-22 09:00", 5},
		{"east, over a whole date", newYork, "2026-12-21 20:00",
			auckland, "2026-12-23 08:00", 5},
		{"east, but a day too late", newYork, "2026-12-21 20:00",
			auckland, "2026-12-24 08:00", 1},
		{"at home, one day missed", oslo, "2026-12-21 20:00",
			oslo, "2026-12-23 08:00", 1},
		{"at home, one day missed, just past midnight",
			oslo, "2026-12-21 20:00", oslo, "2026-12-23 00:30", 1},
	} {
		p.at(c.zone, c.clock)
		pr := &Progress{StreakDays: 3,
			StreakLast: dayBefore(Today())}
		p.right(pr)
		p.at(c.toZone, c.toClock)
		p.right(pr)
		p.streak(c.name, pr, c.days, c.toClock[:10])
	}
}

// The first time the game is opened after 2026-12-22, when the browser
// and Android left UTC: a streak the old game would have kept is kept,
// and so is one played on each of the player's own days.
func TestFirstDayAfterUTC(t *testing.T) {
	const byNight = "at night, then by day"
	p := newPlayer(t)
	for _, c := range []struct {
		name        string
		zone, last  string // last played, by the old game
		first       string // first opened, with the new
		days, count int    // the streak then, and after an answer
	}{
		{"noon to noon", oslo,
			"2026-12-21 12:00", "2026-12-22 12:00", 4, 5},
		{"later the same day", oslo,
			"2026-12-22 12:00", "2026-12-22 18:00", 4, 4},
		{"night after night", oslo,
			"2026-12-22 00:30", "2026-12-23 00:30", 4, 5},
		{byNight, oslo,
			"2026-12-22 00:30", "2026-12-23 12:00", 4, 5},
		{"still Tuesday in UTC", oslo,
			"2026-12-21 12:00", "2026-12-23 00:30", 4, 5},
		{"in summer", oslo,
			"2027-07-01 01:30", "2027-07-02 01:30", 4, 5},
		{"a day missed by any clock", oslo,
			"2026-12-21 12:00", "2026-12-23 12:00", 0, 1},
		{"evening, tomorrow in UTC", newYork,
			"2026-12-21 20:00", "2026-12-21 21:00", 4, 4},
		{"evening, then morning", newYork,
			"2026-12-21 20:00", "2026-12-22 09:00", 4, 4},
		{"evening to evening", newYork,
			"2026-12-21 20:00", "2026-12-22 20:00", 4, 4},
		{"morning to morning", newYork,
			"2026-12-21 09:00", "2026-12-22 09:00", 4, 5},
		{"afternoon to morning", auckland,
			"2026-12-21 13:30", "2026-12-22 08:00", 4, 5},
		{"morning to morning, a date behind", auckland,
			"2026-12-22 08:00", "2026-12-23 08:00", 4, 5},
	} {
		for _, logged := range []bool{true, false} {
			name := c.name
			if !logged {
				name += ", not logged"
			}
			// what the old game kept, all of it in UTC
			p.at(c.zone, c.last)
			last := p.now.UTC()
			day := last.Format(time.DateOnly)
			pr := &Progress{StreakDays: 4, StreakLast: day,
				GoalDay: day, GoalDone: 9}
			if logged {
				pr.RightAt(last)
			}
			days, count := c.days, c.count
			if !logged && c.name == byNight {
				// nothing tells of the night, and the old game
				// would have broken the streak too
				days, count = 0, 1
			}

			p.at(c.zone, c.first)
			pr.RollDay()
			if pr.StreakDays != days {
				t.Errorf("%s: opened with %d days, want %d",
					name, pr.StreakDays, days)
			}
			p.right(pr)
			p.streak(name, pr, count, c.first[:10])
			p.now = p.now.AddDate(0, 0, 1)
			p.right(pr)
			p.streak(name+", the day after", pr, count+1, Today())
		}
	}
}

// The evening the new game comes, west of UTC, today's goal goes on.
func TestGoalGoesOnAfterUTC(t *testing.T) {
	p := newPlayer(t)
	p.at(newYork, "2026-12-21 21:00")
	pr := &Progress{StreakDays: 4, StreakLast: "2026-12-22",
		GoalDay: "2026-12-22", GoalDone: 12}
	pr.RollDay()
	if pr.GoalDay != "2026-12-21" || pr.GoalDone != 12 {
		t.Errorf("got %d on %s, want 12 on 2026-12-21", pr.GoalDone,
			pr.GoalDay)
	}
}

// An old game on another device, still on UTC, breaks a streak played
// just past midnight in Norway, since its today is the day before. The
// new game mends it.
func TestStreakBrokenByAnOldDevice(t *testing.T) {
	const day21, day22 = "2026-12-21", "2026-12-22"
	p := newPlayer(t)
	for name, pr := range map[string]*Progress{ // as the old game left it
		"opened": {StreakLast: day22,
			BrokenDays: 9, BrokenLast: day22, GoalDay: day21},
		"played": {StreakDays: 1, StreakLast: day21,
			BrokenDays: 9, BrokenLast: day22, GoalDay: day21},
	} {
		p.at(oslo, "2026-12-22 09:00")
		pr.RollDay()
		p.streak(name, pr, 9, day22)
		if pr.BrokenDays != 0 {
			t.Errorf("%s: still %d broken", name, pr.BrokenDays)
		}
		p.at(oslo, "2026-12-23 09:00")
		p.right(pr)
		p.streak(name+", the day after", pr, 10, "2026-12-23")
	}
	// the old game played for two days more: the 21st to the 23rd
	pr := &Progress{StreakDays: 3, StreakLast: "2026-12-23",
		BrokenDays: 9, BrokenLast: day22, GoalDay: day22}
	p.at(oslo, "2026-12-23 09:00")
	pr.RollDay()
	p.streak("played on", pr, 10, "2026-12-23")
}

// West of UTC an old game's evening is the next day already. Whoever
// played earlier the same day too got two days of the streak for one, and
// gets one of them back when this game opens, but only where the log
// tells of every day of it.
func TestDayCountedTwice(t *testing.T) {
	type answer struct {
		by    *time.Location // the game's clock; nil is the player's
		clock string         // the player's
	}
	utc := time.UTC // the old game's
	noons := []answer{{nil, "2026-12-19 12:00"}, {nil, "2026-12-20 12:00"}}
	p := newPlayer(t)
	for _, c := range []struct {
		name     string
		answers  []answer
		unlogged int // so many of the first are not in the log
		days     int // the streak then, on the 21st at 21:00
	}{
		{"noon here, evening there", append(noons,
			answer{nil, "2026-12-21 12:00"},
			answer{utc, "2026-12-21 20:00"}), 0, 3},
		{"noon and evening there", []answer{
			{utc, "2026-12-20 12:00"}, {utc, "2026-12-21 12:00"},
			{utc, "2026-12-21 20:00"}}, 0, 2},
		{"evenings alone", []answer{
			{utc, "2026-12-19 20:00"}, {utc, "2026-12-20 20:00"},
			{utc, "2026-12-21 20:00"}}, 0, 3},
		{"begun in the evening, then noon and evening", []answer{
			{utc, "2026-12-19 20:00"}, {utc, "2026-12-20 12:00"},
			{utc, "2026-12-20 20:00"}, {utc, "2026-12-21 12:00"},
			{utc, "2026-12-21 20:00"}}, 0, 3},
		{"the log does not tell all", append(noons,
			answer{nil, "2026-12-21 12:00"},
			answer{utc, "2026-12-21 20:00"}), 1, 4},
	} {
		pr := &Progress{}
		var log []AnswerRecord
		for i, a := range c.answers {
			p.at(newYork, a.clock)
			if a.by != nil {
				p.zone = a.by
			}
			p.right(pr)
			if i >= c.unlogged {
				log = append(log, AnswerRecord{Time: Now()})
			}
		}

		p.at(newYork, "2026-12-21 21:00")
		pr.DropDoubleDay(log)
		pr.RollDay()
		p.streak(c.name, pr, c.days, "2026-12-21")
		pr.DropDoubleDay(log) // opened once more
		p.streak(c.name+", again", pr, c.days, "2026-12-21")
		p.at(newYork, "2026-12-22 12:00")
		p.right(pr)
		p.streak(c.name+", the day after", pr, c.days+1, "2026-12-22")
	}
}

// Two days by the clock where they were played are two, though both are
// one in the place the player has come to.
func TestTwoDaysBeforeAJourney(t *testing.T) {
	p := newPlayer(t)
	pr := &Progress{}
	var log []AnswerRecord
	for _, clock := range []string{"2026-12-22 23:30", "2026-12-23 00:30"} {
		p.at(auckland, clock)
		p.right(pr)
		log = append(log, AnswerRecord{Time: Now()})
	}
	p.at("America/Los_Angeles", "2026-12-22 20:00")
	pr.DropDoubleDay(log)
	pr.RollDay()
	p.streak("over the date line", pr, 2, "2026-12-22")
}

// Two devices' progress, joined by the server on a day that has begun:
// whether the streak goes on is judged then too, and the goal is kept.
func TestStreakJoinedToday(t *testing.T) {
	p := newPlayer(t)
	for _, c := range []struct {
		name, last string // last answered at home, in New York
		zone, now  string
		days       int
	}{
		{"yesterday", "2026-12-21 20:00",
			newYork, "2026-12-22 08:00", 4},
		{"over a whole date", "2026-12-21 20:00",
			auckland, "2026-12-23 08:00", 4},
		{"a day missed", "2026-12-21 20:00",
			newYork, "2026-12-23 08:00", 0},
	} {
		p.at(newYork, c.last)
		pr := &Progress{StreakDays: 4, StreakLast: Today()}
		pr.RightAt(Now())
		p.at(c.zone, c.now)
		pr.GoalDay, pr.GoalDone = Today(), 9
		pr.RollDay()
		if pr.StreakDays != c.days || pr.GoalDone != 9 {
			t.Errorf("%s: %d days, goal at %d; want %d and 9",
				c.name, pr.StreakDays, pr.GoalDone, c.days)
		}
		if c.days == 0 && pr.BrokenDays != 4 {
			t.Errorf("%s: can't be repaired", c.name)
		}
	}
}

// The last answer on each clock counts: in Auckland, one device gone by
// UTC and one by the clock. By UTC no day is missed yet.
func TestStreakByTheLastOfEachClock(t *testing.T) {
	p := newPlayer(t)
	p.at(auckland, "2026-12-26 20:00")
	old := p.now.UTC()
	p.at(auckland, "2026-12-26 20:20")
	later := Now()
	p.at(auckland, "2026-12-28 06:20")
	for _, c := range []struct {
		name    string
		answers []time.Time
		days    int
	}{
		{"both", []time.Time{old, later}, 4},
		{"only by the clock", []time.Time{later}, 0},
	} {
		pr := &Progress{StreakDays: 4, StreakLast: "2026-12-26"}
		pr.RightAt(c.answers...)
		pr.RollDay()
		if pr.StreakDays != c.days {
			t.Errorf("%s: %d days, want %d", c.name,
				pr.StreakDays, c.days)
		}
	}
}

// Answers logged in UTC and answers logged by the player's clock fall
// on the player's days alike.
func TestOldTimesReadByTheClock(t *testing.T) {
	p := newPlayer(t)
	p.at(oslo, "2027-01-01 09:00")
	for _, c := range []struct {
		written   string
		days, mon int // ago
	}{
		{"2026-12-31T23:30:00Z", 0, 0}, // half past midnight
		{"2027-01-01T00:30:00+01:00", 0, 0},
		{"2026-12-31T22:30:00Z", 1, 1},
		{"2026-12-30T23:30:00Z", 1, 1},
	} {
		at, err := time.Parse(time.RFC3339, c.written)
		if err != nil {
			t.Fatal(err)
		}
		d, m := daysAgo(at), monthsAgo(at)
		if d != c.days || m != c.mon {
			t.Errorf("%s: %d days, %d months ago; want %d, %d",
				c.written, d, m, c.days, c.mon)
		}
	}
}

// The Vekeprøve is due seven dates later by the clock, over the night
// summer time begins too, and one dated in UTC is not due at once.
func TestWeeklyTestByTheClock(t *testing.T) {
	p := newPlayer(t)
	for _, c := range []struct {
		taken, zone, clock string
		due                bool
	}{
		{"2026-03-24", oslo, "2026-03-30 23:59", false},
		{"2026-03-24", oslo, "2026-03-31 00:01", true},
		{"2026-03-25", newYork, "2026-03-24 21:00", false},
	} {
		p.at(c.zone, c.clock)
		pr := &Progress{WeeklyTests: []WeeklyTest{{Day: c.taken}}}
		if got := pr.WeeklyTestDue(Now(), 7); got != c.due {
			t.Errorf("taken %s, now %s: due %v", c.taken,
				c.clock, got)
		}
	}
}
