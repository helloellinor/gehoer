package drill

import (
	"testing"
	"time"
)

// RepairGoal counts the days missed once per pair of days, and counts
// anew when the day moves on.
func TestRepairGoalFollowsTheDay(t *testing.T) {
	day := time.Date(2026, 12, 18, 9, 0, 0, 0, time.Local)
	Now = func() time.Time { return day }
	defer func() { Now = time.Now }()
	p := &Progress{StreakDays: 9, StreakLast: "2026-12-16"}
	p.RightAt(day.AddDate(0, 0, -2)) // by the same clock
	p.RollDay()                      // one day missed
	if got := p.RepairGoal(20); got != 40 {
		t.Fatalf("one missed day: %d, want 40", got)
	}
	if got := p.RepairGoal(20); got != 40 {
		t.Fatalf("asked again: %d, want 40", got)
	}
	day = day.AddDate(0, 0, 2) // not played: three missed now
	p.RollDay()
	if got := p.RepairGoal(20); got != 80 {
		t.Fatalf("three missed days: %d, want 80", got)
	}
	day = day.AddDate(0, 0, 1) // four: too many
	p.RollDay()
	if got := p.RepairGoal(20); got != 0 {
		t.Fatalf("four missed days: %d, want 0", got)
	}
}
