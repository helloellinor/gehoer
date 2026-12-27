package game

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"gehoer/internal/drill"
	"gehoer/internal/praise"
)

// The folders in testdata/oldsave named after a commit were written by
// the game as it was there, on GitHub, on 2026-12-23: 963923e, which the
// friends had at gehoer/spel, and 2cc50c7, the test page's. A player made
// up for it played eleven days: lessons in most programs, Tonestige and
// Faste forteikn, rhythm in a tempo of the player's own, hidden tones
// named, Spel, gjentaking and two Vekeprøver, with a streak that broke and
// one that goes on.
//
// The ones called phone were written as in the browser and on Android,
// where the day was UTC's, and those called mac by the clock of a Mac, in
// Norway and in New York. No real player's files are here.
//
// Beside the three saved files lies shown.jsonl: what the old version
// showed when it opened them, on the last evening, the next day and the
// day after. None of them is ever written again. A difference is what a
// player with the old game would lose, or find changed, on getting this.

// savesShown is every number the game shows of a player's files, at one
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

// showSaves is what the game, just opened, shows.
func showSaves(g *Game) savesShown {
	p, c := g.Progress, g.Cards
	st := c.Statistics()
	s := savesShown{
		At:      drill.Now(),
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
		Began:      g.DayBegan,

		Medals: map[string]int{}, Struggled: map[string]bool{},

		Lang: p.Lang,
		Off: map[string]bool{"voice": p.VoiceOff, "buzz": p.BuzzOff,
			"remind": p.RemindOff, "keyNames": p.KeyNamesOff,
			"compare": p.CompareOff},
		Tempo: p.RhythmBpm,
	}
	s.Soonest, _ = c.Soonest()
	for id, card := range c.Cards {
		s.CardsDue[id] = card.Due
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
				known := g.masteryOf(k, shape, bass)
				s.Medals[key] = record.Medal(k, shape, bass)
				s.Struggled[key] = known.Struggled()
			}
		}
	}
	s.BassMedal = record.BassMedal()
	return s
}

// asWritten is s as shown.jsonl would have it, with every time in UTC and
// nothing told apart that JSON writes alike. Lessons, programs and shapes
// the old version did not have are left out: the game may get more.
func (s savesShown) asWritten(t *testing.T, old savesShown) savesShown {
	t.Helper()
	line, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	out := readShown(t, line)
	onlyOld(out.Open, old.Open)
	for key, was := range old.Open {
		// locked for good then, on the pages that save no score
		id, _, _ := strings.Cut(key, "/")
		if (id == stepsID || id == keySigsID) && out.Open[key] {
			out.Open[key] = was
		}
	}
	onlyOld(out.Passed, old.Passed)
	onlyOld(out.Medals, old.Medals)
	onlyOld(out.Struggled, old.Struggled)
	return out
}

func onlyOld[V any](got, old map[string]V) {
	maps.DeleteFunc(got, func(key string, _ V) bool {
		_, known := old[key]
		return !known
	})
}

func readShown(t *testing.T, line []byte) (s savesShown) {
	t.Helper()
	if err := json.Unmarshal(line, &s); err != nil {
		t.Fatal(err)
	}
	s.At, s.Soonest, s.Began = s.At.UTC(), s.Soonest.UTC(), s.Began.UTC()
	for id, due := range s.CardsDue {
		s.CardsDue[id] = due.UTC()
	}
	return s
}

// clockIn puts the player in a zone for the rest of the test, with the
// clock at that moment.
func clockIn(t *testing.T, zone string, now time.Time) {
	t.Helper()
	there, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	was, offset := drill.Now, drill.UTCOffset
	t.Cleanup(func() { drill.Now, drill.UTCOffset = was, offset })
	drill.UTCOffset = func(at time.Time) int {
		_, ahead := at.In(there).Zone()
		return ahead
	}
	drill.Now = func() time.Time { return drill.Local(now) }
}

// openOldSave opens the game on a copy of the files a version left, and
// gives the folder of the copy.
func openOldSave(t *testing.T, version string) (g *Game, dir string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	drill.BuildShapes()
	dir = filepath.Dir(drill.LoadCards().LogPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"framgang.json", "kort.json",
		"svar.jsonl"} {
		err := os.WriteFile(filepath.Join(dir, f),
			readFile(t, filepath.Join(oldSave, version, f)), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
	g = rightGame()
	g.Programs = drill.BuildPrograms()
	g.Progress, g.Cards = drill.LoadProgress(), drill.LoadCards()
	g.readAnswers()
	g.Progress.RollDay() // as the first frame does
	return g, dir
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Whoever comes from an old version finds every number as it was, on that
// day and on the days after, and what is saved then has lost nothing.
func TestSavesOfOldVersions(t *testing.T) {
	const oslo, newYork = "Europe/Oslo", "America/New_York"
	for _, c := range []struct{ version, zone string }{
		// the player's own zone, which these versions did not know
		{"963923e-phone", oslo}, {"963923e-phone", newYork},
		{"2cc50c7-phone", oslo}, {"2cc50c7-phone", newYork},
		{"963923e-mac", oslo},
		{"2cc50c7-mac", newYork},
	} {
		shown := bytes.Split(bytes.TrimSpace(readFile(t, filepath.Join(
			oldSave, c.version, "shown.jsonl"))), []byte("\n"))
		if len(shown) != 3 {
			t.Fatalf("%s: %d moments, want 3", c.version,
				len(shown))
		}
		for i, line := range shown {
			old := readShown(t, line)
			name := fmt.Sprintf("%s in %s, %s", c.version, c.zone,
				old.At.Format("January 2"))
			t.Run(name, func(t *testing.T) {
				clockIn(t, c.zone, old.At)
				g, dir := openOldSave(t, c.version)
				compareShown(t, old, showSaves(g))
				if i == 0 { // no new day has begun yet
					sameFiles(t, g, c.version, dir)
				}
			})
		}
	}
}

// compareShown compares every number shown now with the old version's.
func compareShown(t *testing.T, old, now savesShown) {
	t.Helper()
	want := reflect.ValueOf(old)
	got := reflect.ValueOf(now.asWritten(t, old))
	for i := range want.NumField() {
		w, g := want.Field(i).Interface(), got.Field(i).Interface()
		if !reflect.DeepEqual(g, w) {
			t.Errorf("%s: shows %v, and the old version %v",
				want.Type().Field(i).Name, g, w)
		}
	}
}

// sameFiles saves what was read, and finds the files as the old version
// wrote them, to the letter: no field is unknown here, and lost.
func sameFiles(t *testing.T, g *Game, version, dir string) {
	t.Helper()
	g.Progress.Save()
	g.Cards.Save()
	for _, f := range []string{"framgang.json", "kort.json"} {
		got := readFile(t, filepath.Join(dir, f))
		want := readFile(t, filepath.Join(oldSave, version, f))
		if !bytes.Equal(got, want) {
			t.Errorf("%s saved again is\n%s\nwant\n%s", f, got,
				want)
		}
	}
}
