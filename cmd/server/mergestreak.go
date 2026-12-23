package main

// Merging the streak of two devices on one account. Nothing calls this
// yet, as in mergelogs.go.
//
// The higher of two streaks would be wrong both ways: a streak that
// ended in spring would beat the one going on now, and two that fill
// each other's gaps would stay two. A streak is days, so it is the days
// that are joined:
//
//	phone    Mon Tue Wed Thu Fri          5 days, last on Friday
//	laptop                       Sat      1 day, last on Saturday
//	merged   Mon Tue Wed Thu Fri Sat      6 days, last on Saturday
//
// Each device tells of two runs of days, the streak it has and the one
// that broke before it, and the joined log has every day with a right
// answer. A repaired streak is a run as long as any other, so a repair
// (drill.Progress.Repair) is not undone by a device that has not heard
// of it.
//
// The days are dates, and two devices need not have the same one at the
// same moment: an old game goes by UTC, and players travel. Three
// nights in a row in Norway, the second on a new game:
//
//	old game   19th 23:30Z                         21st 23:30Z
//	new game                 21st 00:30+01:00
//	dates      19th          21st                  21st
//
// No line has the 20th, and yet no night was missed. The game has the
// same trouble on one device, and how it judges it is used here too
// (drill.NoDayMissed): when no day went by between two answers, the
// dates between them count as played. That may give a day too many now
// and then, but never breaks a streak that was kept.
//
// Whether the streak is broken today is not said here. That hangs on
// the player's clock at this moment, which the server does not know, and
// the game does. So the last run of days is always given as the streak,
// and the game breaks it when it opens, if a day was missed
// (drill.Progress.RollDay). A streak that one device had broken so is
// then broken again.
//
// Days that are not logged have no clock. When two devices of different
// clocks take turns at those alone, a night may seem to be missed.
//
// One thing is forgotten, by the game as here: a run older than the one
// that broke last, if its days are not in the log either (key signatures,
// whole and half steps, rhythm, and repaired days are not). Three
// devices that each fill in gaps between such runs may then get a
// shorter streak in one order than in another.

import (
	"cmp"
	"slices"
	"time"

	"gehoer/internal/drill"
)

// streak is what framgang.json says of the streak: the one going on,
// and the one that broke, while it may be repaired.
type streak struct {
	days       int
	last       string // YYYY-MM-DD
	brokenDays int
	brokenLast string
}

func streakOf(p *drill.Progress) streak {
	return streak{p.StreakDays, p.StreakLast, p.BrokenDays, p.BrokenLast}
}

// dayRun is days in a row, from first to last, each the number of days
// since 1970.
type dayRun struct{ first, last int }

func (r dayRun) days() int { return r.last - r.first + 1 }

// dayNumber reads a day as the progress writes it.
func dayNumber(day string) (n int, ok bool) {
	t, err := time.Parse(time.DateOnly, day)
	return int(t.Unix() / (24 * 60 * 60)), err == nil
}

func dayName(n int) string {
	return time.Unix(int64(n)*24*60*60, 0).UTC().Format(time.DateOnly)
}

// noDayMissed reports whether no day went by between two answers, by
// the clock of either.
//
// An old game's line, in UTC, does not say what the player's clock was.
// Beside a line that does, the player gets the benefit of the doubt: of
// two times less than 48 hours apart, there is a clock somewhere that
// puts them on the same day or on two in a row.
func noDayMissed(a, b logLine) bool {
	_, offsetA := a.at.Zone()
	_, offsetB := b.at.Zone()
	if (offsetA == 0) != (offsetB == 0) &&
		b.at.Sub(a.at) < 48*time.Hour {
		return true
	}
	return drill.NoDayMissed(a.day, a.at, b.at)
}

// playedRuns is the days with a right answer, each with the days before
// it that no clock missed. The answers are both devices', the oldest
// first.
func playedRuns(answers []logLine) []dayRun {
	type played struct {
		line        logLine
		day, offset int
	}
	// the last right answer of each day on each clock, of the last days:
	// not only the last one of all, since that may be the one on the
	// clock furthest behind
	var recent []played
	var runs []dayRun
	for _, line := range answers {
		day, ok := dayNumber(line.day)
		if !line.right || !ok {
			continue
		}
		_, offset := line.at.Zone()
		run := dayRun{day, day}
		recent = slices.DeleteFunc(recent, func(p played) bool {
			return p.day == day && p.offset == offset ||
				line.at.Sub(p.line.at) > 3*24*time.Hour
		})
		for _, p := range recent {
			if p.day < run.first-1 && noDayMissed(p.line, line) {
				run.first = p.day
			}
		}
		recent = append(recent, played{line, day, offset})
		// a day's answers mostly lie together: once is enough
		if n := len(runs); n == 0 || runs[n-1] != run {
			runs = append(runs, run)
		}
	}
	return runs
}

// mergeStreaks joins the days of the streaks and those of the answers.
func mergeStreaks(streaks []streak, answers []logLine) streak {
	runs := playedRuns(answers)
	add := func(days int, last string) {
		if n, ok := dayNumber(last); ok && days > 0 {
			runs = append(runs, dayRun{n - days + 1, n})
		}
	}
	var merged streak
	for _, s := range streaks {
		add(s.days, s.last)
		add(s.brokenDays, s.brokenLast)
		merged.last = max(merged.last, s.last)
	}
	if len(runs) == 0 {
		return merged // no streak yet, or none that can be read
	}

	// runs that overlap, or follow each other day by day, are one
	slices.SortFunc(runs, func(a, b dayRun) int {
		return cmp.Or(cmp.Compare(a.first, b.first),
			cmp.Compare(a.last, b.last))
	})
	whole := runs[:1]
	for _, r := range runs[1:] {
		if now := &whole[len(whole)-1]; r.first <= now.last+1 {
			now.last = max(now.last, r.last)
		} else {
			whole = append(whole, r)
		}
	}

	current := whole[len(whole)-1]
	merged = streak{days: current.days(), last: dayName(current.last)}
	if len(whole) > 1 {
		broken := whole[len(whole)-2]
		merged.brokenDays = broken.days()
		merged.brokenLast = dayName(broken.last)
	}
	return merged
}
