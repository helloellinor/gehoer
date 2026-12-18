package game

import (
	"testing"
	"time"

	"gehoer/internal/localization"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

func TestCardsAndStatistics(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	BuildShapes(localization.NewNynorskLocalization("C", "dur"))

	c := LoadCards()
	fifthUp := Card{Kind: KindInterval, Shape: R5}
	octaveUp := Card{Kind: KindInterval, Shape: R8}
	bassFifth := Card{Kind: KindInterval, Shape: R5, Bass: true}
	c.Introduce(fifthUp)
	c.Introduce(octaveUp)
	c.Introduce(fifthUp) // twice is still one card
	if len(c.Cards) != 2 {
		t.Fatalf("want 2 cards, got %d", len(c.Cards))
	}
	if n := c.DueCount(time.Now()); n != 2 {
		t.Fatalf("new cards should be due at once, got %d due", n)
	}
	if got := c.Known(KindInterval, false, false); len(got) != 2 || got[0] != R5 || got[1] != R8 {
		t.Fatalf("known = %v", got)
	}
	// the bass clef has cards of its own, and choices of its own
	c.Introduce(bassFifth)
	if len(c.Cards) != 3 || c.DueCount(time.Now()) != 3 {
		t.Fatalf("a fifth in the bass clef should be a card of its own: %d cards", len(c.Cards))
	}
	if got := c.Known(KindInterval, true, false); len(got) != 1 || got[0] != R5 {
		t.Fatalf("known in the bass clef = %v", got)
	}
	c.Review(bassFifth.Id(), fsrs.Good)
	c.Review(bassFifth.Id(), fsrs.Good)
	if n := c.DueCount(time.Now()); n != 2 {
		t.Fatalf("the bass card reviewed, the treble cards still due: %d due", n)
	}
	delete(c.Cards, bassFifth.Id())

	fifth := fifthUp.Id()
	again := c.Review(fifth, fsrs.Again)
	if d := time.Until(again); d <= 0 || d > 5*time.Minute {
		t.Fatalf("a wrong answer should come back within minutes, got %v", d)
	}
	octave := octaveUp.Id()
	c.Review(octave, fsrs.Good)
	later := c.Review(octave, fsrs.Good)
	if time.Until(later) < 12*time.Hour {
		t.Fatalf("two right answers should push the card at least a day away, got %v", time.Until(later))
	}
	if n := c.DueCount(time.Now()); n != 0 {
		t.Fatalf("nothing should be due right after reviewing, got %d", n)
	}

	// the cards survive a restart
	if again := LoadCards(); len(again.Cards) != 2 || !again.Cards[octave].Due.Equal(later) {
		t.Fatalf("cards were not saved and loaded intact")
	}

	// three fifths, two of them heard as octaves, from G and from A
	c.Log(AnswerRecord{Time: time.Now(), Kind: int(KindInterval), Shape: R5, Chosen: R8, Style: int(StyleUp), Root: 32})
	c.Log(AnswerRecord{Time: time.Now(), Kind: int(KindInterval), Shape: R5, Chosen: R8, Style: int(StyleTogether), Root: 33})
	c.Log(AnswerRecord{Time: time.Now(), Kind: int(KindInterval), Shape: R5, Chosen: R5, Style: int(StyleUp), Root: 28})
	st := c.Statistics()
	if st.Answers != 3 || st.Wrong != 2 || len(st.Confusions) != 1 {
		t.Fatalf("statistics = %+v", st)
	}
	cf := st.Confusions[0]
	if cf.Asked != R5 || cf.Chosen != R8 || cf.Count != 2 || cf.AskedTotal != 3 ||
		cf.ByStyle[StyleUp] != 1 || cf.ByStyle[StyleTogether] != 1 || cf.ByRoot[4] != 1 || cf.ByRoot[5] != 1 {
		t.Fatalf("confusion = %+v", cf)
	}
}

func TestBonusStatistics(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	BuildShapes(localization.NewNynorskLocalization("C", "dur"))
	c := LoadCards()
	c.LogBonus(BonusRecord{Shape: R4, Tone: "b", Typed: "h", Result: "feil"})
	c.LogBonus(BonusRecord{Shape: R4, Tone: "b", Typed: "h", Result: "feil"})
	c.LogBonus(BonusRecord{Shape: R4, Tone: "b", Typed: "b", Result: "sein"})
	c.LogBonus(BonusRecord{Shape: R5, Tone: "g", Typed: "g", Result: "stjerne"})
	c.LogBonus(BonusRecord{Shape: R5, Tone: "fiss", Typed: "", Result: "hoppa"})

	st := c.BonusStatistics()
	if st.Rounds != 5 || st.Stars != 1 || st.Slow != 1 || st.Wrong != 2 || st.Skipped != 1 {
		t.Fatalf("totals = %+v", st)
	}
	worst := st.ByTone[0]
	if worst.Name != "b" || worst.Right != 1 || worst.Total != 3 || worst.Typed["h"] != 2 {
		t.Fatalf("worst tone = %+v", worst)
	}
	if iv := st.ByInterval[0]; iv.Name != "rein kvart" || iv.Right != 1 || iv.Total != 3 {
		t.Fatalf("worst interval = %+v", iv)
	}
	if len(st.ByTone) != 2 {
		t.Fatalf("a skipped round should not count for a tone: %+v", st.ByTone)
	}
}

// Every id a card writes is read back as it was; anything else is refused.
func TestParseCard(t *testing.T) {
	BuildShapes(localization.NewNynorskLocalization("C", "dur"))
	for k := range Shapes {
		for i := range Shapes[k] {
			for st := Style(0); st < StyleCount; st++ {
				for _, bass := range []bool{false, true} {
					want := Card{Kind(k), i, st, bass,
						Kind(k) == KindDegree && bass}
					got, ok := ParseCard(want.Id())
					if !ok || got != want {
						t.Fatalf("%q read as %v %v",
							want.Id(), got, ok)
					}
				}
			}
		}
	}
	for _, bad := range []string{"", "1", "1/2", "1/2/", "1/2/3/4", "1/2/3/f/f", "0/0/0/g", "a/1/1", "0/0/x", "-1/0/0", "0/999/0"} {
		if _, ok := ParseCard(bad); ok {
			t.Errorf("%q was read as a card", bad)
		}
	}
}

// A rhythm card's id is read back as it was, one hand or two.
func TestRhythmCard(t *testing.T) {
	for _, bars := range [][2][]int{
		{{CellTa, CellTaka, CellTaka, CellTa}},
		{{CellTaka, CellTa, CellTaa}, {CellTa, CellTa, CellTa, CellTa}},
	} {
		id := RhythmCardID(6, bars)
		st, got, ok := ParseRhythmCard(id)
		if !ok || st != 6 || !Usable(id) ||
			!SameBar(got[HandR], bars[HandR]) ||
			!SameBar(got[HandL], bars[HandL]) {
			t.Fatalf("%q read as %d %v %v", id, st, got, ok)
		}
	}
	if _, _, ok := ParseRhythmCard("r/99/0"); ok {
		t.Fatal("a stage that does not exist was read")
	}
}
