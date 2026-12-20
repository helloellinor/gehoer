package game

import (
	"fmt"
	"gehoer/internal/drill"
	"gehoer/internal/praise"
	"gehoer/internal/voice"
	"strings"
	"testing"
	"time"
)

func daysBack(n int) string {
	return time.Now().AddDate(0, 0, -n).Format("2006-01-02")
}

// A missed day breaks the streak, which is kept as broken; yesterday
// keeps it whole.
func TestStreakBreaks(t *testing.T) {
	p := &drill.Progress{StreakDays: 9, StreakLast: daysBack(3)}
	p.RollDay()
	if p.StreakDays != 0 || p.BrokenDays != 9 ||
		p.BrokenLast != daysBack(3) {
		t.Fatalf("two missed days: got %d days, broken %d on %s",
			p.StreakDays, p.BrokenDays, p.BrokenLast)
	}
	if p.GoalDone != drill.HeadStart {
		t.Fatalf("a new day starts the goal at %d, got %d",
			drill.HeadStart, p.GoalDone)
	}
	p = &drill.Progress{StreakDays: 4, StreakLast: daysBack(1)}
	p.RollDay()
	if p.StreakDays != 4 || p.BrokenDays != 0 {
		t.Fatalf("yesterday counts: got %d, broken %d",
			p.StreakDays, p.BrokenDays)
	}
}

// Catching up: on the day of coming back, the goal for today and for
// each missed day repairs the streak, the missed days counted as kept;
// not after more than CatchUpDays missed, nor on a later day.
func TestStreakCatchUp(t *testing.T) {
	cases := []struct {
		missed, want int
	}{{1, 2 * dailyGoal}, {3, 4 * dailyGoal}, {drill.CatchUpDays + 1, 0}}
	for _, c := range cases {
		p := &drill.Progress{StreakDays: 9,
			StreakLast: daysBack(c.missed + 1)}
		p.RollDay()
		if got := p.RepairGoal(dailyGoal); got != c.want {
			t.Errorf("%d missed: repair goal %d, want %d",
				c.missed, got, c.want)
		}
	}
	// back after one missed day, the first right answer played
	p := &drill.Progress{StreakDays: 9, StreakLast: daysBack(2)}
	p.RollDay()
	p.StreakDays, p.StreakLast = 1, drill.Today()
	if p.RepairGoal(dailyGoal) == 0 || !p.Repair() {
		t.Fatal("the streak should be repairable today")
	}
	if p.StreakDays != 11 || p.StreakLast != drill.Today() ||
		p.BrokenDays != 0 {
		t.Fatalf("repaired: got %d days, last %s, broken %d; want 11",
			p.StreakDays, p.StreakLast, p.BrokenDays)
	}
	// a day later the new streak has two days: too late to catch up
	p = &drill.Progress{StreakDays: 2, StreakLast: drill.Today(),
		BrokenDays: 9, BrokenLast: daysBack(3)}
	if p.RepairGoal(dailyGoal) != 0 {
		t.Fatal("catching up is for the day of coming back only")
	}
}

// A teacher's repair before the pupil has played today carries the
// streak through yesterday, so today's play goes on with it.
func TestStreakRepairNotYetPlayed(t *testing.T) {
	p := &drill.Progress{StreakDays: 5, StreakLast: daysBack(10)}
	p.RollDay()
	if !p.Repair() {
		t.Fatal("nothing to repair")
	}
	if p.StreakLast != daysBack(1) || p.StreakDays != 5+9 {
		t.Fatalf("got %d days through %s, want 14 through yesterday",
			p.StreakDays, p.StreakLast)
	}
	if p.Repair() {
		t.Fatal("repaired twice")
	}
}

// The texts for catching up say the goal the code counts to.
func TestCatchUpTexts(t *testing.T) {
	for missed := 1; missed <= drill.CatchUpDays; missed++ {
		goal := fmt.Sprint(dailyGoal * (missed + 1))
		s := voice.CatchUpText(missed)
		if !strings.HasPrefix(s, goal+" ") {
			t.Errorf("%d missed: %q should begin with %s",
				missed, s, goal)
		}
	}
	// said as written: the voice adds no second full stop
	for _, s := range []string{voice.CatchUpText(2), "Rekkja er bøtt!",
		"Læraren har bøtt rekkja di!"} {
		w := voice.SpokenOf(s, praise.RankNames)
		if len(w) != 1 || w[0] != s {
			t.Errorf("%q is said as %q", s, w)
		}
	}
}
