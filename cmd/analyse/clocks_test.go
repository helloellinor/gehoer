package main

import (
	"strings"
	"testing"
	"time"

	"gehoer/internal/drill"
)

// inNorway has the program run in Norway for the test, as the server
// does.
func inNorway(t *testing.T) {
	t.Helper()
	zone, err := time.LoadLocation("Europe/Oslo")
	if err != nil {
		t.Skip(err)
	}
	here := time.Local
	t.Cleanup(func() { time.Local = here })
	time.Local = zone
}

func moment(t *testing.T, at string) time.Time {
	t.Helper()
	m, err := time.Parse(time.RFC3339, at)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// rightAnswers are right ones, given at these times.
func rightAnswers(t *testing.T, times ...string) []answer {
	t.Helper()
	var out []answer
	for _, at := range times {
		out = append(out, answer{Time: moment(t, at)})
	}
	return out
}

// A streak goes on, or not, or nobody can know.
func TestStreakByThePlayersClock(t *testing.T) {
	inNorway(t)
	for _, c := range []struct {
		what    string
		answers []string // right ones, the last ones
		last    string   // the day the streak was last kept
		now     string
		want    streakState
	}{
		{"kept today", []string{"2026-12-22T08:00:00+01:00"},
			"2026-12-22", "2026-12-22T20:00:00Z", streakAlive},
		{"kept yesterday", []string{"2026-12-21T08:00:00+01:00"},
			"2026-12-21", "2026-12-22T20:00:00Z", streakAlive},
		{"a day missed", []string{"2026-12-20T08:00:00+01:00"},
			"2026-12-20", "2026-12-22T20:00:00Z", streakBroken},
		// 23:30Z is past midnight in Norway: the 23rd, and the 21st
		// is two days ago. Here it is; in New York it is not
		{"just broken", []string{"2026-12-21T08:00:00+01:00"},
			"2026-12-21", "2026-12-22T23:30:00Z", streakBroken},
		{"New York", []string{"2026-12-21T08:00:00-05:00"},
			"2026-12-21", "2026-12-22T23:30:00Z", streakAlive},
		{"New York, later", []string{"2026-12-21T08:00:00-05:00"},
			"2026-12-21", "2026-12-23T05:30:00Z", streakBroken},
		// the old game wrote the 20th, but it was the 21st in Norway
		{"an old line", []string{"2026-12-01T08:00:00+01:00",
			"2026-12-20T23:30:00Z"},
			"2026-12-20", "2026-12-22T20:00:00Z", streakAlive},
		// and only Norway's clock, or one near it, makes it so
		{"nothing but old lines", []string{"2026-12-20T23:30:00Z"},
			"2026-12-20", "2026-12-22T11:00:00Z", streakUnsure},
		{"old, and kept today", []string{"2026-12-22T08:00:00Z"},
			"2026-12-22", "2026-12-22T20:00:00Z", streakAlive},
		{"old, and long ago", []string{"2026-12-01T08:00:00Z"},
			"2026-12-01", "2026-12-22T20:00:00Z", streakBroken},
		{"no answer", nil,
			"2026-12-15", "2026-12-22T20:00:00Z", streakBroken},
		{"no streak", nil, "", "2026-12-22T20:00:00Z", streakBroken},
	} {
		answers := rightAnswers(t, c.answers...)
		got := streakAt(progress{StreakDays: 5, StreakLast: c.last},
			playerClock{clockOf(answers), lastRight(answers)},
			moment(t, c.now))
		if got != c.want {
			t.Errorf("%s: %d, want %d", c.what, got, c.want)
		}
	}
}

// What the page says is what the game does when it is opened, for every
// hour of some days.
func TestStreakIsTheGames(t *testing.T) {
	inNorway(t)
	now, offset := drill.Now, drill.UTCOffset
	defer func() { drill.Now, drill.UTCOffset = now, offset }()

	kept := moment(t, "2026-12-20T21:00:00+01:00")
	for _, hours := range []int{-8, 1, 13} {
		zone := time.FixedZone("", hours*60*60)
		answers := []answer{{Time: kept.In(zone)}}
		last := kept.In(zone).Format(time.DateOnly)
		c := playerClock{clockOf(answers), lastRight(answers)}
		for h := range 80 {
			at := kept.Add(time.Duration(h) * time.Hour)
			drill.Now = func() time.Time { return at.In(zone) }
			game := drill.Progress{StreakDays: 5, StreakLast: last}
			game.RightAt(c.right...)
			game.RollDay()
			got := streakAt(progress{StreakDays: 5,
				StreakLast: last}, c, at)
			if (got == streakAlive) != (game.StreakDays > 0) {
				t.Errorf("%+d, %d hours after: %d, the game %d",
					hours, h, got, game.StreakDays)
			}
		}
	}
}

// An old line in UTC gets the day of the player's clock, in summer time
// too when it is Norway's.
func TestDaysByThePlayersClock(t *testing.T) {
	inNorway(t)
	const summer, winter = "2026-07-01T22:30:00Z", "2026-12-01T23:30:00Z"
	for _, c := range []struct {
		newer, inSummer, inWinter string
	}{
		{"2026-12-22T09:00:00+01:00", "2026-07-02", "2026-12-02"},
		{"2026-12-22T09:00:00-05:00", "2026-07-01", "2026-12-01"},
		{"2026-12-22T09:00:00Z", "2026-07-01", "2026-12-01"},
	} {
		answers := rightAnswers(t, summer, winter, c.newer)
		setClock(answers, clockOf(answers))
		if answers[0].date() != c.inSummer ||
			answers[1].date() != c.inWinter {
			t.Errorf("with %s: %s and %s", c.newer,
				answers[0].date(), answers[1].date())
		}
	}
}

// Two devices' logs, one after the other, and more right answers than
// are looked at.
func TestLastRight(t *testing.T) {
	var answers []answer
	from := moment(t, "2026-12-20T08:00:00+01:00")
	for i := range 2 * lastAsked {
		answers = append(answers,
			answer{Time: from.Add(time.Duration(i) * time.Second)})
	}
	latest := from.Add(24 * time.Hour)
	answers = append([]answer{{Time: latest},
		{Time: latest.Add(time.Hour), Chosen: 1}}, answers...)
	if got := lastRight(answers); len(got) != 1 ||
		!got[0].Equal(latest) {
		t.Errorf("last right %v, want %v", got, latest)
	}
}

// The page says so when it does not know.
func TestUnsureStreakIsShown(t *testing.T) {
	s := site{&store{folder: t.TempDir()}}
	var b strings.Builder
	data := pageData{analysis: &analysis{}, AnyUnsure: true,
		Players: []player{{Name: "ola", ShortName: "ola",
			StreakDays: 5, Unsure: true}}}
	if err := s.template().Execute(&b, data); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{" 5?</td>",
		"klokka hos spelaren er ukjend"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("%q is not on the page", want)
		}
	}
}
