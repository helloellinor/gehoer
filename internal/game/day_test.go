package game

import (
	"os"
	"path/filepath"
	"testing"
	"time"
	_ "time/tzdata" // the zones, also where the machine has none

	"gehoer/internal/drill"
)

// norway puts the player in Norway for the rest of the test, with the
// clock at the time given there. Go's own zone is left as it is, so the
// platform's word is what counts.
func norway(t *testing.T, clock string) (now time.Time) {
	t.Helper()
	oslo, err := time.LoadLocation("Europe/Oslo")
	if err != nil {
		t.Fatal(err)
	}
	now, err = time.ParseInLocation("2006-01-02 15:04", clock, oslo)
	if err != nil {
		t.Fatal(err)
	}
	was, offset := drill.Now, drill.UTCOffset
	t.Cleanup(func() { drill.Now, drill.UTCOffset = was, offset })
	drill.UTCOffset = func(at time.Time) int {
		_, ahead := at.In(oslo).Zone()
		return ahead
	}
	drill.Now = func() time.Time { return drill.Local(now) }
	return now
}

// The files of the web game as it was until 2026-12-22, played at half
// past midnight on Monday and Tuesday and dated a day too early. Opened
// on Wednesday the streak is whole, and the answers are Tuesday's.
func TestStreakFromAnOldLog(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	norway(t, "2026-12-23 12:00")
	drill.BuildShapes()
	c := drill.LoadCards()
	line := func(at, chosen string) string {
		return `{"time":"` + at + `","kind":0,"shape":6,"chosen":` +
			chosen + `,"style":0,"root":28}` + "\n"
	}
	err := os.MkdirAll(filepath.Dir(c.LogPath), 0o755)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(c.LogPath, []byte(
		line("2026-12-20T23:30:00Z", "6")+
			line("2026-12-21T23:30:00Z", "6")+
			line("2026-12-22T10:00:00Z", "5")), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	_, began, lastRight := loadMastery(c)

	if !began.IsZero() {
		t.Errorf("today began at %v, before anything was played", began)
	}
	if len(lastRight) != 1 ||
		drill.DayOf(lastRight[0]) != "2026-12-22" {
		t.Errorf("last right %v, want Tuesday the 22nd", lastRight)
	}
	p := &drill.Progress{StreakDays: 2, StreakLast: "2026-12-21",
		GoalDay: "2026-12-21"}
	p.RightAt(lastRight...)
	p.RollDay()
	if p.StreakDays != 2 || p.BrokenDays != 0 {
		t.Errorf("%d days, broken %d; want 2 and none", p.StreakDays,
			p.BrokenDays)
	}
}

// The reminder rings at the same time of day on both sides of the night
// the clock is moved.
func TestRemindAtOverSummerTime(t *testing.T) {
	for _, c := range []struct{ now, want string }{
		{"2026-03-28 18:00", "2026-03-29T18:00:00+02:00"},
		{"2026-10-24 18:00", "2026-10-25T18:00:00+01:00"},
	} {
		now := drill.Local(norway(t, c.now))
		got := remindAt(now, now, true).Format(time.RFC3339)
		if got != c.want {
			t.Errorf("played %s: rings %s, want %s", c.now, got,
				c.want)
		}
	}
}
