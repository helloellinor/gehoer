package drill

import (
	"os"
	"strings"
	"testing"

	"gehoer/internal/files"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// Two games open at once, as in two tabs: each has its progress in
// memory. What the one has won, the other does not take away.
func TestTwoGamesKeepEachOthersProgress(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	today := Today()
	a := LoadProgress()
	a.StreakDays, a.StreakLast = 4, dayBefore(today)
	a.Save()
	b := LoadProgress()

	a.XP, a.BestLevel, a.Stars = 500, 7, 3
	a.StreakDays, a.StreakLast = 5, today
	a.GoalDay, a.GoalDone = today, 12
	a.Record("intervall", 0, 90)
	a.RecordScore("spel", 800)
	a.WeeklyTests = append(a.WeeklyTests,
		WeeklyTest{Day: today, Right: 8, Total: 10})
	a.Save()
	b.XP = 40
	b.VoiceOff = true
	b.Record("intervall", 0, 60)
	b.Record("akkord", 1, 70)
	a.AddStar()

	got := LoadProgress()
	if got.XP != 500 || got.BestLevel != 7 || got.Stars != 4 ||
		got.StreakDays != 5 || got.StreakLast != today ||
		got.GoalDone != 12 || got.Scores["spel"] != 800 ||
		got.Best["intervall/0"] != 90 || got.Best["akkord/1"] != 70 ||
		len(got.WeeklyTests) != 1 {
		t.Errorf("saved %+v", got)
	}
}

// A streak that breaks, stays broken: the game's own last save is not
// taken for another's.
func TestOwnSaveIsNoOther(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	p := LoadProgress()
	p.StreakDays, p.StreakLast = 9, dayAfter(Today(), -5)
	p.Save()
	p.RollDay()
	if got := LoadProgress(); got.StreakDays != 0 || got.BrokenDays != 9 {
		t.Errorf("streak %d, broken %d", got.StreakDays, got.BrokenDays)
	}
}

func TestTwoGamesKeepEachOthersCards(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	BuildShapes()
	fifth := Card{Kind: KindInterval, Shape: Perf5}.ID()
	octave := Card{Kind: KindInterval, Shape: Octave}.ID()
	a, b := LoadCards(), LoadCards()
	a.IntroduceID(fifth)
	a.Review(fifth, fsrs.Good)
	b.IntroduceID(fifth) // met only, after a's review
	b.IntroduceID(octave)
	got := LoadCards().Cards
	if len(got) != 2 || got[fifth].LastReview.IsZero() {
		t.Errorf("saved %v", got)
	}
}

// unreadable makes a saved file one that can't be read, until the
// function it gives is called.
func unreadable(t *testing.T, path string) (mend func()) {
	t.Helper()
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(path); err == nil {
		t.Skip("the file is read all the same (as root?)")
	}
	return func() {
		if err := os.Chmod(path, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// A save that can't be read, for a fault of the disk or of permission, is
// left as it is. What is played meanwhile is saved beside it, also from
// one start to the next, and joined to it when it can be read again.
func TestUnreadableSaveIsNeverWrittenOver(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	BuildShapes()
	today := Today()
	fifth := Card{Kind: KindInterval, Shape: Perf5}.ID()
	octave := Card{Kind: KindInterval, Shape: Octave}.ID()
	p := LoadProgress()
	p.XP, p.Stars, p.BestLevel = 5000, 40, 9
	p.StreakDays, p.StreakLast = 30, dayBefore(today)
	p.Save()
	LoadCards().IntroduceID(fifth)
	path, cards := savedPath(t, "framgang.json"), savedPath(t, "kort.json")
	before, _ := os.ReadFile(path)
	cardsBefore, _ := os.ReadFile(cards)

	mend, mendCards := unreadable(t, path), unreadable(t, cards)
	for range 2 { // two starts
		p = LoadProgress()
		p.RollDay() // as home does at once
		p.XP += 10
		p.AddStar()
		p.StreakDays, p.StreakLast = 1, today
		p.Save()
		LoadCards().IntroduceID(octave)
	}
	mend()
	mendCards()
	if got, _ := os.ReadFile(path); string(got) != string(before) {
		t.Fatalf("framgang.json written over: %s", got)
	}
	if got, _ := os.ReadFile(cards); string(got) != string(cardsBefore) {
		t.Fatalf("kort.json written over: %s", got)
	}

	for range 2 { // joined once, not at each start
		p = LoadProgress()
		if p.XP != 5020 || p.Stars != 42 || p.BestLevel != 9 ||
			p.StreakDays != 31 || p.StreakLast != today {
			t.Errorf("joined: %+v", p)
		}
		if n := len(LoadCards().Cards); n != 2 {
			t.Errorf("%d cards, want 2", n)
		}
	}
	all, _ := os.ReadDir(strings.TrimSuffix(path, "/framgang.json"))
	if len(all) != 2 {
		t.Errorf("left behind: %v", all)
	}
}

// Nor when the one beside can't be read either: then nothing is saved.
func TestNothingSavedWhenNothingIsRead(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := savedPath(t, "framgang.json")
	for _, name := range []string{path, path + apartEnd} {
		err := files.WriteSaved(name, []byte(`{"xp":70}`))
		if err != nil {
			t.Fatal(err)
		}
		defer unreadable(t, name)()
	}
	p := LoadProgress()
	p.XP = 1
	p.Save()
	for _, name := range []string{path, path + apartEnd} {
		if st, err := os.Stat(name); err != nil || st.Size() != 9 {
			t.Errorf("%s was written over", name)
		}
	}
}
