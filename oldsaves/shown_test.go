package game

import (
	"fmt"
	"time"

	"gehoer/internal/drill"
	"gehoer/internal/praise"
)

// savesShown is every number the game shows of a player's saves, at one
// moment.
type savesShown struct {
	At time.Time

	// the statistics page
	Answers, Wrong int
	Asked, Got     [12]int
	Mixed          [12][12]int
	Days           [14]int
	Months         [6]int

	// gjentaking
	Cards, Due             int
	Soonest                time.Time
	CardsDue               map[string]time.Time
	WeeklyDue, ReviewReady bool
	WeeklyTests            []drill.WeeklyTest

	// the lessons
	Best   map[string]int  // by lesson, those tried
	Open   map[string]bool // by lesson
	Passed map[string]int  // by program

	// the home screen, and the board
	Scores                 map[string]int
	Stars, XP, BestLevel   int
	Rank, RankInto         int
	StreakDays, BrokenDays int
	StreakLast, BrokenLast string
	PlayedToday            bool
	GoalDay                string
	GoalDone, RepairGoal   int
	Began                  time.Time // today's first answer

	// the collection
	Medals    map[string]int
	BassMedal int
	Struggled map[string]bool

	// the settings
	Lang  string
	Off   map[string]bool
	Tempo map[string]float64
}

// openSaves reads the saved files, as when the game is opened.
func openSaves(g *Game) {
	g.Progress, g.Cards = drill.LoadProgress(), drill.LoadCards()
	readLog(g)
	g.Progress.RollDay()
}

// show is what the game, just opened, shows.
func show(g *Game) savesShown {
	p, c := g.Progress, g.Cards
	st := c.Statistics()
	s := savesShown{
		At:      drill.Now().UTC(),
		Answers: st.Answers, Wrong: st.Wrong,
		Asked: st.Asked, Got: st.Got, Mixed: st.Mixed,
		Days: st.Days, Months: st.Months,

		Cards: c.Count(), Due: c.DueCount(drill.Now()),
		CardsDue:  map[string]time.Time{},
		WeeklyDue: g.weeklyTestDue(), ReviewReady: g.reviewReady(),
		WeeklyTests: p.WeeklyTests,

		Best: map[string]int{}, Open: map[string]bool{},
		Passed: map[string]int{},

		Scores: p.Scores,
		Stars:  p.Stars, XP: p.XP, BestLevel: p.BestLevel,
		StreakDays: p.StreakDays, StreakLast: p.StreakLast,
		BrokenDays: p.BrokenDays, BrokenLast: p.BrokenLast,
		PlayedToday: p.PlayedToday(),
		GoalDay:     p.GoalDay, GoalDone: p.GoalDone,
		RepairGoal: p.RepairGoal(dailyGoal),
		Began:      g.DayBegan.UTC(),

		Medals: map[string]int{}, Struggled: map[string]bool{},

		Lang: p.Lang,
		Off: map[string]bool{"voice": p.VoiceOff, "buzz": p.BuzzOff,
			"remind": p.RemindOff, "keyNames": p.KeyNamesOff,
			"compare": p.CompareOff},
		Tempo: p.RhythmBpm,
	}
	soonest, _ := c.Soonest()
	s.Soonest = soonest.UTC()
	for id, card := range c.Cards {
		s.CardsDue[id] = card.Due.UTC()
	}
	for i, prog := range g.Programs {
		s.Passed[prog.ID] = p.Passed(prog)
		for n := range prog.Lessons {
			key := drill.LessonKey(prog.ID, n)
			s.Open[key] = g.LessonOpen(i, n)
			if best, tried := p.BestScore(prog.ID, n); tried {
				s.Best[key] = best
			}
		}
	}
	s.Rank, s.RankInto, _ = praise.RankOf(p.XP)
	record := medalRecord{&g.core}
	for _, k := range []drill.Kind{drill.KindInterval, drill.KindChord,
		drill.KindScale, drill.KindDegree} {
		for shape := range drill.HeardOf(k) {
			for _, bass := range []bool{false, true} {
				key := fmt.Sprintf("%d/%d bass=%v", k, shape,
					bass)
				s.Medals[key] = record.Medal(k, shape, bass)
				s.Struggled[key] = struggles(g, k, shape, bass)
			}
		}
	}
	s.BassMedal = record.BassMedal()
	return s
}
