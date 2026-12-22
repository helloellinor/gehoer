//go:build darwin

package main

import (
	"testing"
	"time"
)

// The system tells the offset of the moment asked about, in winter and
// in summer, and hears of a new zone while the game runs.
func TestUTCOffset(t *testing.T) {
	winter := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	summer := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		zone           string
		winter, summer int // hours
	}{
		{"Europe/Oslo", 1, 2},
		{"America/New_York", -5, -4},
		{"Pacific/Auckland", 13, 12},
		{"UTC", 0, 0},
	} {
		t.Setenv("TZ", c.zone)
		if got := utcOffset(winter); got != c.winter*3600 {
			t.Errorf("%s in winter: %d s, want %d h", c.zone, got,
				c.winter)
		}
		if got := utcOffset(summer); got != c.summer*3600 {
			t.Errorf("%s in summer: %d s, want %d h", c.zone, got,
				c.summer)
		}
	}
}

func BenchmarkUTCOffset(b *testing.B) {
	now := time.Now()
	for b.Loop() {
		utcOffset(now)
	}
}
