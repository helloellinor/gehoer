package game

import (
	"testing"
	"time"

	"gehoer/localization"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

func TestCardsAndStatistics(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	buildShapes(localization.NewNynorskLocalization("C", "dur"))

	c := loadCards()
	c.introduce(kindInterval, r5, styleUp)
	c.introduce(kindInterval, r8, styleUp)
	c.introduce(kindInterval, r5, styleUp) // twice is still one card
	if len(c.Cards) != 2 {
		t.Fatalf("want 2 cards, got %d", len(c.Cards))
	}
	if n := c.dueCount(time.Now()); n != 2 {
		t.Fatalf("new cards should be due at once, got %d due", n)
	}
	if got := c.known(kindInterval); len(got) != 2 || got[0] != r5 || got[1] != r8 {
		t.Fatalf("known = %v", got)
	}

	fifth := cardID(kindInterval, r5, styleUp)
	again := c.review(fifth, fsrs.Again)
	if d := time.Until(again); d <= 0 || d > 5*time.Minute {
		t.Fatalf("a wrong answer should come back within minutes, got %v", d)
	}
	octave := cardID(kindInterval, r8, styleUp)
	c.review(octave, fsrs.Good)
	later := c.review(octave, fsrs.Good)
	if time.Until(later) < 12*time.Hour {
		t.Fatalf("two right answers should push the card at least a day away, got %v", time.Until(later))
	}
	if n := c.dueCount(time.Now()); n != 0 {
		t.Fatalf("nothing should be due right after reviewing, got %d", n)
	}

	// the cards survive a restart
	if again := loadCards(); len(again.Cards) != 2 || !again.Cards[octave].Due.Equal(later) {
		t.Fatalf("cards were not saved and loaded intact")
	}

	// three fifths, two of them heard as octaves, from G and from A
	c.log(answerRecord{Time: time.Now(), Kind: int(kindInterval), Shape: r5, Chosen: r8, Style: int(styleUp), Root: 32})
	c.log(answerRecord{Time: time.Now(), Kind: int(kindInterval), Shape: r5, Chosen: r8, Style: int(styleTogether), Root: 33})
	c.log(answerRecord{Time: time.Now(), Kind: int(kindInterval), Shape: r5, Chosen: r5, Style: int(styleUp), Root: 28})
	st := c.statistics()
	if st.answers != 3 || st.wrong != 2 || len(st.confusions) != 1 {
		t.Fatalf("statistics = %+v", st)
	}
	cf := st.confusions[0]
	if cf.asked != r5 || cf.chosen != r8 || cf.count != 2 || cf.askedTotal != 3 ||
		cf.byStyle[styleUp] != 1 || cf.byStyle[styleTogether] != 1 || cf.byRoot[4] != 1 || cf.byRoot[5] != 1 {
		t.Fatalf("confusion = %+v", cf)
	}
}

func TestBonusStatistics(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	buildShapes(localization.NewNynorskLocalization("C", "dur"))
	c := loadCards()
	c.logBonus(bonusRecord{Shape: r4, Tone: "b", Typed: "h", Result: "feil"})
	c.logBonus(bonusRecord{Shape: r4, Tone: "b", Typed: "h", Result: "feil"})
	c.logBonus(bonusRecord{Shape: r4, Tone: "b", Typed: "b", Result: "sein"})
	c.logBonus(bonusRecord{Shape: r5, Tone: "g", Typed: "g", Result: "stjerne"})
	c.logBonus(bonusRecord{Shape: r5, Tone: "fiss", Typed: "", Result: "hoppa"})

	st := c.bonusStatistics()
	if st.rounds != 5 || st.stars != 1 || st.slow != 1 || st.wrong != 2 || st.skipped != 1 {
		t.Fatalf("totals = %+v", st)
	}
	worst := st.byTone[0]
	if worst.name != "b" || worst.right != 1 || worst.total != 3 || worst.typed["h"] != 2 {
		t.Fatalf("worst tone = %+v", worst)
	}
	if iv := st.byInterval[0]; iv.name != "rein kvart" || iv.right != 1 || iv.total != 3 {
		t.Fatalf("worst interval = %+v", iv)
	}
	if len(st.byTone) != 2 {
		t.Fatalf("a skipped round should not count for a tone: %+v", st.byTone)
	}
}
