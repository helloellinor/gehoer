package drill

import "time"

// WeeklyTest is one Vekeprøve: the day it was taken, its score, and
// every answer (none in tests kept before 2026-12-18's evening).
type WeeklyTest struct {
	Day     string             `json:"day"` // YYYY-MM-DD
	Right   int                `json:"right"`
	Total   int                `json:"total"`
	Answers []WeeklyTestAnswer `json:"answers,omitempty"`
}

// WeeklyTestAnswer is one question of a Vekeprøve: the interval asked
// and the one answered, as shape numbers (drill.Shapes).
type WeeklyTestAnswer struct {
	Asked  int `json:"asked"`
	Chosen int `json:"chosen"`
}

// WeeklyTestDue reports whether days have gone since the last
// Vekeprøve, or none was ever taken.
func (p *Progress) WeeklyTestDue(now time.Time, days int) bool {
	n := len(p.WeeklyTests)
	if n == 0 {
		return true
	}
	last, err := time.ParseInLocation("2006-01-02",
		p.WeeklyTests[n-1].Day, now.Location())
	if err != nil {
		return true
	}
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	// by the hour, rounded: a day of summer time is still a day
	gone := int(today.Sub(last).Hours()/24 + 0.5)
	return gone >= days
}

// LastWeeklyTest is the Vekeprøve before the one being taken, if any.
func (p *Progress) LastWeeklyTest() (WeeklyTest, bool) {
	if len(p.WeeklyTests) == 0 {
		return WeeklyTest{}, false
	}
	return p.WeeklyTests[len(p.WeeklyTests)-1], true
}

// RecordWeeklyTest keeps today's Vekeprøve, and returns it.
func (p *Progress) RecordWeeklyTest(answers []WeeklyTestAnswer) WeeklyTest {
	t := WeeklyTest{Day: Today(), Total: len(answers), Answers: answers}
	for _, a := range answers {
		if a.Asked == a.Chosen {
			t.Right++
		}
	}
	p.WeeklyTests = append(p.WeeklyTests, t)
	p.Save()
	return t
}
