package drill

import (
	"os"
	"testing"
	"time"

	"gehoer/internal/localization"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// The tests keep their saved files under a HOME of their own; on
// Linux the files follow XDG_CONFIG_HOME first, where it is set, and
// the tests would share the player's own (CI sets it).
func TestMain(m *testing.M) {
	os.Unsetenv("XDG_CONFIG_HOME")
	os.Exit(m.Run())
}

// Introducing a lesson's cards writes the cards' file once, and only
// when a card is new; the count of due cards follows every review.
func TestIntroduceAllAndDueSummary(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	BuildShapes(localization.NewNynorskLocalization("C", "dur"))
	c := LoadCards()
	batch := []Card{
		{Kind: KindInterval, Shape: R5},
		{Kind: KindInterval, Shape: R8},
		{Kind: KindInterval, Shape: R5}, // the same twice in one batch
	}
	c.IntroduceAll(batch)
	if len(c.Cards) != 2 || c.version != 1 {
		t.Fatalf("got %d cards, version %d; want 2, 1",
			len(c.Cards), c.version)
	}
	// known cards again: kort.json is not written again
	c.IntroduceAll(batch)
	if c.version != 1 {
		t.Fatalf("saved for nothing: version = %d, want 1", c.version)
	}
	if n := c.DueCount(time.Now()); n != 2 {
		t.Fatalf("DueCount = %d, want 2", n)
	}
	c.Review(batch[0].ID(), fsrs.Good)
	c.Review(batch[0].ID(), fsrs.Good)
	if n := c.DueCount(time.Now()); n != 1 {
		t.Fatalf("DueCount after review = %d, want 1", n)
	}
}

// Several changes inside one batch are written once, at its end, and
// none of them is lost.
func TestProgressBatchCoalescesWrites(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	p := LoadProgress()
	p.BeginBatch()
	p.AddStar()
	p.Record("intervall", 0, 90)
	p.RecordScore("spel", 500)
	if !p.dirty {
		t.Fatal("expected dirty flag during batch")
	}
	p.EndBatch()
	if p.dirty {
		t.Fatal("expected dirty flag cleared after EndBatch")
	}
	reloaded := LoadProgress()
	if reloaded.Stars != 1 || reloaded.Scores["spel"] != 500 {
		t.Fatalf("coalesced save lost state: %+v", reloaded)
	}
}

// The time left is counted from Now, not from the real clock, so a
// picture of it is the same whatever day it is taken.
func TestInWordsFromNow(t *testing.T) {
	day := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	Now = func() time.Time { return day }
	defer func() { Now = time.Now }()
	got := InWords(day.Add(8 * 24 * time.Hour))
	if want := "om 8 dagar"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Outside gjentaking, the first answer of a day grades a card and the
// rest of that day leave it be; a card the store lacks is not made.
func TestReviewOnceADay(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	BuildShapes(localization.NewNynorskLocalization("C", "dur"))
	day := time.Date(2026, 12, 18, 9, 0, 0, 0, time.Local)
	Now = func() time.Time { return day }
	defer func() { Now = time.Now }()
	c := LoadCards()
	id := Card{Kind: KindInterval, Shape: R5}.ID()
	c.IntroduceID(id)
	if !c.ReviewOnce(id, fsrs.Good) {
		t.Fatal("the first answer of the day did not grade")
	}
	reps := c.Cards[id].Reps
	day = day.Add(3 * time.Hour)
	if c.ReviewOnce(id, fsrs.Again) || c.Cards[id].Reps != reps {
		t.Fatal("a second answer the same day graded the card")
	}
	day = day.Add(24 * time.Hour)
	if !c.ReviewOnce(id, fsrs.Good) {
		t.Fatal("the first answer of the next day did not grade")
	}
	if c.ReviewOnce("0/99/0", fsrs.Good) || len(c.Cards) != 1 {
		t.Fatal("graded a card the store does not have")
	}
}
