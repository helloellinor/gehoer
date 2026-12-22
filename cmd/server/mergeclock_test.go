package main

import (
	"testing"
	"time"
	_ "time/tzdata" // the clocks, also where the machine has none

	"gehoer/internal/drill"
)

// The streak of devices that go by different clocks: an old game, which
// went by UTC in the browser until 2026-12-22, beside a new one, which
// goes by the player's own clock; and players who travel.

const (
	oslo     = "Europe/Oslo"
	newYork  = "America/New_York"
	auckland = "Pacific/Auckland"
	kolkata  = "Asia/Kolkata"
)

func zone(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

// setClock makes it at, on a clock that goes by loc.
func setClock(at time.Time, loc *time.Location) {
	drill.UTCOffset = func(t time.Time) int {
		_, offset := t.In(loc).Zone()
		return offset
	}
	drill.Now = func() time.Time { return drill.Local(at) }
}

// keepClock sets the clock back when the test ends.
func keepClock(t *testing.T) {
	now, offset := drill.Now, drill.UTCOffset
	t.Cleanup(func() { drill.Now, drill.UTCOffset = now, offset })
}

// loaded is the progress of a document as the game reads it, with the
// last right answers of its log.
func loaded(t *testing.T, document []byte) drill.Progress {
	t.Helper()
	files := filesOf(t, document)
	p := gameProgress(t, files)
	for _, line := range readLog(files[answersKey]) {
		if line.right {
			p.RightAt(line.at)
		}
	}
	return *p
}

// opened is the progress when the game opens, by the clock that is set:
// the game judges whether the streak still goes on.
func opened(p drill.Progress) drill.Progress {
	p.RollDay()
	return p
}

// checkStreak opens what was merged, at different times after the last
// answer and in different places. The streak must never be shorter than
// the one that either device would have shown there alone.
func checkStreak(t *testing.T, seed uint64, merged []byte,
	devices ...*player) {
	t.Helper()
	keepClock(t)
	last := devices[0].last
	for _, p := range devices {
		if p.last.After(last) {
			last = p.last
		}
	}
	days := func(p drill.Progress) int { return opened(p).StreakDays }
	whole := loaded(t, merged)
	// A streak that was broken by the clock where the last answer was
	// given is broken: a journey after that does not mend it.
	var alone []drill.Progress
	for _, p := range devices {
		setClock(last, last.Location())
		if p.old {
			setClock(last, time.UTC)
		}
		if d := loaded(t, p.document(t)); days(d) > 0 {
			alone = append(alone, d)
		}
	}
	places := []*time.Location{last.Location()}
	if !atHome(seed) {
		places = append(places, zone(t, oslo), zone(t, newYork),
			zone(t, auckland), zone(t, kolkata))
	}
	for _, hours := range []int{0, 5, 10, 20, 26, 34, 48, 80} {
		at := last.Add(time.Duration(hours) * time.Hour)
		for _, place := range places {
			setClock(at, place)
			got, had := days(whole), 0
			for _, p := range alone {
				had = max(had, days(p))
			}
			if got < had {
				t.Errorf("seed %d, %v: streak %d, alone %d",
					seed, at.In(place), got, had)
			}
			if hours == 80 && got > 0 {
				t.Errorf("seed %d: not broken", seed)
			}
		}
	}
}

// checkExact is for a player at home: the streak is the dates in a row
// with a right answer, up to the last. When summer time begins it may
// be longer: an answer in the first hour of a day is then still on the
// day before by the clock of the last one, here as in the game.
func checkExact(t *testing.T, seed uint64, merged []byte) {
	t.Helper()
	files := filesOf(t, merged)
	dates, offsets := map[string]bool{}, map[int]bool{}
	last := ""
	for _, line := range readLog(files[answersKey]) {
		if line.right {
			_, offset := line.at.Zone()
			offsets[offset] = true
			dates[line.day] = true
			last = max(last, line.day)
		}
	}
	want := 0
	for n, ok := dayNumber(last); ok && dates[dayName(n)]; n-- {
		want++
	}
	got := gameProgress(t, files).StreakDays
	if got < want || got > want && len(offsets) == 1 {
		t.Errorf("seed %d: streak %d, want %d", seed, got, want)
	}
}

// turn is one answer, or one look at the game without any.
type turn struct {
	device string // "old" goes by UTC, the others by the clock
	zone   string
	clock  string // the player's
	looks  bool   // opens the game, and does not play
}

func TestStreakByTwoClocks(t *testing.T) {
	keepClock(t)
	for _, c := range []struct {
		name  string
		turns []turn
		// days is what the player should see at the last turn, and
		// extra how many days too many are put up with
		days, extra int
	}{
		{"old and new, three nights", []turn{
			{"old", oslo, "2026-12-20 00:30", false},
			{"new", oslo, "2026-12-21 00:30", false},
			{"old", oslo, "2026-12-22 00:30", false}}, 3, 0},
		{"old for two nights, then new", []turn{
			{"old", oslo, "2026-12-20 00:30", false},
			{"old", oslo, "2026-12-21 00:30", false},
			{"new", oslo, "2026-12-22 00:30", false}}, 3, 1},
		{"old and new, by day", []turn{
			{"old", oslo, "2026-12-20 12:00", false},
			{"new", oslo, "2026-12-21 12:00", false},
			{"old", oslo, "2026-12-22 12:00", false}}, 3, 0},
		{"old and new, the same night", []turn{
			{"old", oslo, "2026-12-22 00:30", false},
			{"new", oslo, "2026-12-22 00:40", false}}, 1, 1},
		{"old and new, the same evening", []turn{
			{"old", newYork, "2026-12-21 20:00", false},
			{"new", newYork, "2026-12-21 20:10", false}}, 1, 1},
		{"old at night, new only looked at the night after", []turn{
			{"old", oslo, "2026-12-21 00:30", false},
			{"new", oslo, "2026-12-22 00:30", true}}, 1, 0},
		{"old and new, a night missed", []turn{
			{"old", oslo, "2026-12-20 00:30", false},
			{"new", oslo, "2026-12-22 00:30", false}}, 1, 0},
		// an old line does not say that the player is in Auckland
		{"new, then old after a flight", []turn{
			{"new", newYork, "2026-04-02 08:20", false},
			{"old", auckland, "2026-04-04 20:00", false}}, 2, 1},
		{"two new, three nights", []turn{
			{"new", oslo, "2026-12-20 00:30", false},
			{"new 2", oslo, "2026-12-21 00:30", false},
			{"new", oslo, "2026-12-22 00:30", false}}, 3, 0},
		{"two new, summer time begins", []turn{
			{"new", oslo, "2026-03-28 00:30", false},
			{"new 2", oslo, "2026-03-29 00:30", false},
			{"new", oslo, "2026-03-30 00:30", false}}, 3, 0},
		{"two new, summer time ends", []turn{
			{"new", oslo, "2026-10-24 23:30", false},
			{"new 2", oslo, "2026-10-25 23:30", false},
			{"new", oslo, "2026-10-26 23:30", false}}, 3, 0},
		{"two new, a day missed", []turn{
			{"new", oslo, "2026-12-20 20:00", false},
			{"new 2", oslo, "2026-12-22 08:00", false}}, 1, 0},
		{"two new, a day missed, and only looked at", []turn{
			{"new", oslo, "2026-12-20 20:00", false},
			{"new 2", oslo, "2026-12-22 08:00", true}}, 0, 0},
		{"west, back into yesterday", []turn{
			{"new", oslo, "2026-12-22 02:00", false},
			{"new 2", newYork, "2026-12-21 21:00", false}}, 1, 1},
		{"east, over a whole date", []turn{
			{"new", newYork, "2026-12-21 20:00", false},
			{"new 2", auckland, "2026-12-23 08:00", false}}, 2, 1},
		{"east, over a whole date, and only looked at", []turn{
			{"new", newYork, "2026-12-21 20:00", false},
			{"new 2", auckland, "2026-12-23 08:00", true}}, 1, 0},
		{"east, a day too late", []turn{
			{"new", newYork, "2026-12-21 20:00", false},
			{"new 2", auckland, "2026-12-24 08:00", false}}, 1, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, b := takeTurns(t, c.turns)
			got := merge(t, a, b, nil)
			same(t, 0, "the other order", merge(t, b, a, nil), got)
			same(t, 0, "again", merge(t, got, a, nil), got)
			p := opened(loaded(t, got))
			if n := p.StreakDays; n < c.days || n > c.days+c.extra {
				t.Errorf("streak %d, last %s; want %d to %d", n,
					p.StreakLast, c.days, c.days+c.extra)
			}
		})
	}
}

// takeTurns plays the turns, and gives the documents of the two devices.
// The clock is left as the player's at the last turn: it is a new game
// that opens what was merged.
func takeTurns(t *testing.T, turns []turn) (first, second []byte) {
	t.Helper()
	players := [2]*player{{}, {}}
	for _, turn := range turns {
		loc := zone(t, turn.zone)
		at, err := time.ParseInLocation("2006-01-02 15:04",
			turn.clock, loc)
		if err != nil {
			t.Fatal(err)
		}
		setClock(at, loc)
		if turn.device == "old" {
			setClock(at, time.UTC)
		}
		p := players[0]
		if turn.device != turns[0].device {
			p = players[1]
		}
		if p.progress.RollDay(); !turn.looks {
			p.right()
		}
		setClock(at, loc)
	}
	return players[0].document(t), players[1].document(t)
}

// right is one right answer now, counted as the game counts it.
func (p *player) right() {
	p.progress.RollDay()
	p.progress.RightAt(drill.Now())
	p.progress.GoalDone++
	if !p.progress.PlayedToday() {
		p.progress.StreakDays++
		p.progress.StreakLast = drill.Today()
	}
	p.answers = append(p.answers, answerLine(drill.Now(), 1, 1))
}
