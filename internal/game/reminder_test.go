package game

import (
	"testing"
	"time"
)

// The reminder rings at the time of day play began, in waking hours,
// tomorrow once today is played, and never within remindQuiet of now.
func TestRemindAt(t *testing.T) {
	at := func(d, h, m int) time.Time {
		return time.Date(2026, 12, d, h, m, 0, 0, time.Local)
	}
	cases := []struct {
		name        string
		now, began  time.Time
		playedToday bool
		want        time.Time
	}{
		{"played: tomorrow, same time",
			at(18, 19, 0), at(18, 17, 40), true, at(19, 17, 40)},
		{"not played, time still ahead",
			at(18, 9, 0), at(17, 17, 40), false, at(18, 17, 40)},
		{"not played, time too near",
			at(18, 17, 30), at(17, 17, 40), false, at(19, 17, 40)},
		{"night owl: held to the evening",
			at(18, 23, 50), at(18, 23, 40), true,
			at(19, remindLatest, 0)},
		{"early bird: held to the morning",
			at(18, 6, 0), at(18, 5, 30), true,
			at(19, remindEarliest, 0)},
	}
	for _, c := range cases {
		got := remindAt(c.now, c.began, c.playedToday)
		if !got.Equal(c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
