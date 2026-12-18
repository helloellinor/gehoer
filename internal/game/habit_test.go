package game

import (
	"gehoer/internal/drill"
	"testing"
	"time"
)

func daysBack(n int) string { return time.Now().AddDate(0, 0, -n).Format("2006-01-02") }

// Missed days are bridged by freezes; with too few the streak is lost.
func TestStreakFreezes(t *testing.T) {
	p := &drill.Progress{StreakDays: 9, StreakLast: daysBack(3), Freezes: 2}
	p.RollDay()
	if p.StreakDays != 9 || p.Freezes != 0 || p.StreakLast != daysBack(1) {
		t.Fatalf("two missed days, two freezes: got %d days, %d freezes, last %s", p.StreakDays, p.Freezes, p.StreakLast)
	}
	if p.GoalDone != drill.HeadStart {
		t.Fatalf("a new day starts the goal at %d, got %d", drill.HeadStart, p.GoalDone)
	}
	p = &drill.Progress{StreakDays: 9, StreakLast: daysBack(3), Freezes: 1}
	p.RollDay()
	if p.StreakDays != 0 {
		t.Fatalf("two missed days, one freeze: the streak should be lost, got %d", p.StreakDays)
	}
	p = &drill.Progress{StreakDays: 4, StreakLast: daysBack(1)}
	p.RollDay()
	if p.StreakDays != 4 {
		t.Fatalf("yesterday counts: got %d", p.StreakDays)
	}
}
