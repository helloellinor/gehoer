package main

// The player's own clock. The game counts days and streaks by it, and so
// must the page: half past midnight in Norway is still yesterday in UTC.
//
// The clock is seen in the answers, which are written with its offset:
//
//	2026-12-22T00:30:00+01:00   Norway in winter
//	2026-12-21T23:30:00Z        UTC
//
// The browser and the phone wrote all in UTC until 2026-12-22, wherever
// the player was. So UTC does not tell of any clock, and one who has
// written nothing else has a clock that is not known. (Nor has one in
// London in winter, whose clock does go by UTC.)

import (
	"slices"
	"time"

	"gehoer/internal/drill"
)

// playerClock is what the log tells of a player's clock.
type playerClock struct {
	zone  *time.Location // nil when it is not known
	right []time.Time    // the last right answers, as written
}

// clockOf is the clock of the latest answer that tells of one, nil when
// none does. Where it goes with the clock here it is taken to be the
// same, so that it is right in summer and winter both; any other is
// only known as so many hours from UTC.
func clockOf(answers []answer) *time.Location {
	var latest time.Time
	for _, a := range answers {
		if _, offset := a.Time.Zone(); offset != 0 &&
			a.Time.After(latest) {
			latest = a.Time
		}
	}
	if latest.IsZero() {
		return nil
	}
	_, theirs := latest.Zone()
	if _, here := latest.Local().Zone(); here == theirs {
		return time.Local
	}
	return time.FixedZone("", theirs)
}

// setClock dates the answers that were written in UTC by the player's
// clock instead. The others have the clock they were given by, which the
// player may have travelled from since.
func setClock(answers []answer, clock *time.Location) {
	if clock == nil {
		return
	}
	for i := range answers {
		if inUTC(answers[i].Time) {
			answers[i].Time = answers[i].Time.In(clock)
		}
	}
}

func inUTC(t time.Time) bool {
	_, offset := t.Zone()
	return offset == 0
}

// lastRight is what the game asks of the log when it judges a streak:
// the last right answers, by each clock (drill.LastByClock).
func lastRight(answers []answer) []time.Time {
	var right []time.Time
	for _, a := range answers {
		if a.right() {
			right = append(right, a.Time)
		}
	}
	// logs from two devices may lie after each other
	slices.SortFunc(right, time.Time.Compare)
	var last []time.Time
	for _, t := range right[max(0, len(right)-lastAsked):] {
		last = drill.LastByClock(last, t)
	}
	return last
}

// lastAsked is how many of the last right answers are looked at for one
// by each clock. A player rarely has more than two.
const lastAsked = 1000

// streakState is whether a streak still goes on.
type streakState int

const (
	streakBroken streakState = iota
	streakUnsure             // it depends on a clock that is not known
	streakAlive
)

// streakAt is what the game would say of the streak, were it opened now.
// It breaks a streak only when it is opened, so the file of one who has
// gone away says that the streak goes on.
//
// The game itself is asked (drill.Progress.RollDayAt). When the player's
// clock is not known it is asked for every clock on earth, and only what
// they all say is sure.
func streakAt(won progress, c playerClock, now time.Time) streakState {
	if won.StreakDays == 0 || won.StreakLast == "" {
		return streakBroken
	}
	clocks := []*time.Location{c.zone}
	if c.zone == nil {
		clocks = everyClock
	}
	alive := 0
	for _, zone := range clocks {
		// it has no file, so nothing is saved
		p := drill.Progress{
			StreakDays: won.StreakDays,
			StreakLast: won.StreakLast,
		}
		p.RightAt(c.right...)
		p.RollDayAt(now.In(zone))
		if p.StreakDays > 0 {
			alive++
		}
	}
	switch alive {
	case 0:
		return streakBroken
	case len(clocks):
		return streakAlive
	}
	return streakUnsure
}

// everyClock is the whole hours there are, from the west to the east.
var everyClock = func() (all []*time.Location) {
	for hours := -12; hours <= 14; hours++ {
		all = append(all, time.FixedZone("", hours*60*60))
	}
	return all
}()
