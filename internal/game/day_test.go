package game

import (
	"os"
	"path/filepath"
	"testing"
	"time"
	_ "time/tzdata" // the zones, also where the machine has none

	"gehoer/internal/commons"
	"gehoer/internal/drill"

	rl "github.com/gen2brain/raylib-go/raylib"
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

	answers := c.Answers()
	began, lastRight := drill.DayBegan(answers), drill.LastRight(answers)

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

// Home stands open over midnight in Norway. When the player's own clock
// says it is the 23rd, though it is still the 22nd in UTC, the day's goal
// begins anew, and the streak kept on the 22nd goes on. Nothing is played
// on the 23rd, so at the next midnight the streak breaks.
func TestDayTurnsWithHomeOpen(t *testing.T) {
	g := rightGame()
	g.Screen, g.HomeGroup = commons.ScreenHome, -1
	// home measures its texts to find its buttons, and with no window
	// there are no fonts: one with a single letter will do
	font := rl.Font{BaseSize: 10, CharsCount: 1,
		Texture: rl.Texture2D{ID: 1 << 30},
		Recs:    &rl.Rectangle{Width: 5}, Chars: &rl.GlyphInfo{}}
	g.DigitFont, g.LogoFont, g.ClefFont = font, font, font
	p := g.Progress
	p.StreakDays, p.StreakLast = 5, "2026-12-22"
	p.GoalDay, p.GoalDone = "2026-12-22", 9
	p.RightAt(drill.Local(norway(t, "2026-12-22 18:00")))
	for _, c := range []struct {
		clock, day   string
		goal, streak int
	}{
		{"2026-12-22 23:59", "2026-12-22", 9, 5},
		{"2026-12-23 00:01", "2026-12-23", drill.HeadStart, 5},
		{"2026-12-23 23:59", "2026-12-23", drill.HeadStart, 5},
		{"2026-12-24 00:01", "2026-12-24", drill.HeadStart, 0},
	} {
		norway(t, c.clock)
		pages[g.Screen].update(g)
		if p.GoalDay != c.day || p.GoalDone != c.goal {
			t.Errorf("%s: goal %d on %s, want %d on %s", c.clock,
				p.GoalDone, p.GoalDay, c.goal, c.day)
		}
		if p.StreakDays != c.streak {
			t.Errorf("%s: a streak of %d days, want %d", c.clock,
				p.StreakDays, c.streak)
		}
	}
	if p.BrokenDays != 5 {
		t.Errorf("a broken streak of %d days, want 5", p.BrokenDays)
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
