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
// A streak that broke is lowered to 0 on purpose, the day the player
// comes back (RollDay). That is not undone either: whether it is broken
// is worked out anew from the days, by the same rule.
//
// One thing is forgotten, by the game as here: a run older than the one
// that broke last, if its days are not in the log either (key
// signatures, whole and half steps, and repaired days are not). Three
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

// mergeStreaks joins the days of the streaks and those played by the
// log. goalDay is the newest day that either device was played on or
// opened: a streak that ended before the day before it is broken.
func mergeStreaks(streaks []streak, played []string,
	goalDay string) streak {
	var runs []dayRun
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
	for _, day := range played {
		add(1, day)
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
	broken := dayRun{0, -1} // none
	if len(whole) > 1 {
		broken = whole[len(whole)-2]
	}
	if today, ok := dayNumber(goalDay); ok && current.last < today-1 {
		merged.days, broken = 0, current
	}
	if broken.days() > 0 {
		merged.brokenDays = broken.days()
		merged.brokenLast = dayName(broken.last)
	}
	return merged
}
