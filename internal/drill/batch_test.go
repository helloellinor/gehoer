package drill

import (
	"testing"
	"time"

	"gehoer/internal/localization"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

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
