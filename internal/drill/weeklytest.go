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
// Vekeprøve, or none was ever taken, or its date cannot be read.
func (p *Progress) WeeklyTestDue(now time.Time, days int) bool {
	last, ok := p.LastWeeklyTest()
	if !ok {
		return true
	}
	due := dayAfter(last.Day, days) // "" when the date cannot be read
	return due == "" || now.Format(time.DateOnly) >= due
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
