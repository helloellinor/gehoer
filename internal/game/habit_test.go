package game

import (
	"testing"
	"time"
)

func daysBack(n int) string { return time.Now().AddDate(0, 0, -n).Format("2006-01-02") }

// Missed days are bridged by freezes; with too few the streak is lost.
func TestStreakFreezes(t *testing.T) {
	p := &Progress{StreakDays: 9, StreakLast: daysBack(3), Freezes: 2}
	p.rollDay()
	if p.StreakDays != 9 || p.Freezes != 0 || p.StreakLast != daysBack(1) {
		t.Fatalf("two missed days, two freezes: got %d days, %d freezes, last %s", p.StreakDays, p.Freezes, p.StreakLast)
	}
	if p.GoalDone != headStart {
		t.Fatalf("a new day starts the goal at %d, got %d", headStart, p.GoalDone)
	}
	p = &Progress{StreakDays: 9, StreakLast: daysBack(3), Freezes: 1}
	p.rollDay()
	if p.StreakDays != 0 {
		t.Fatalf("two missed days, one freeze: the streak should be lost, got %d", p.StreakDays)
	}
	p = &Progress{StreakDays: 4, StreakLast: daysBack(1)}
	p.rollDay()
	if p.StreakDays != 4 {
		t.Fatalf("yesterday counts: got %d", p.StreakDays)
	}
}
