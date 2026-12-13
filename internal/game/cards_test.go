package game

import (
	"testing"
	"time"

	"gehoer/internal/localization"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

func TestCardsAndStatistics(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	buildShapes(localization.NewNynorskLocalization("C", "dur"))

	c := loadCards()
	fifthUp := card{kind: kindInterval, shape: r5}
	octaveUp := card{kind: kindInterval, shape: r8}
	bassFifth := card{kind: kindInterval, shape: r5, bass: true}
	c.introduce(fifthUp)
	c.introduce(octaveUp)
	c.introduce(fifthUp) // twice is still one card
	if len(c.Cards) != 2 {
		t.Fatalf("want 2 cards, got %d", len(c.Cards))
	}
	if n := c.dueCount(time.Now()); n != 2 {
		t.Fatalf("new cards should be due at once, got %d due", n)
	}
	if got := c.known(kindInterval, false, false); len(got) != 2 || got[0] != r5 || got[1] != r8 {
		t.Fatalf("known = %v", got)
	}
	// the bass clef has cards of its own, and choices of its own
	c.introduce(bassFifth)
	if len(c.Cards) != 3 || c.dueCount(time.Now()) != 3 {
		t.Fatalf("a fifth in the bass clef should be a card of its own: %d cards", len(c.Cards))
	}
	if got := c.known(kindInterval, true, false); len(got) != 1 || got[0] != r5 {
		t.Fatalf("known in the bass clef = %v", got)
	}
	c.review(bassFifth.id(), fsrs.Good)
	c.review(bassFifth.id(), fsrs.Good)
	if n := c.dueCount(time.Now()); n != 2 {
		t.Fatalf("the bass card reviewed, the treble cards still due: %d due", n)
	}
	delete(c.Cards, bassFifth.id())

	fifth := fifthUp.id()
	again := c.review(fifth, fsrs.Again)
	if d := time.Until(again); d <= 0 || d > 5*time.Minute {
		t.Fatalf("a wrong answer should come back within minutes, got %v", d)
	}
	octave := octaveUp.id()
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

// Every id a card writes is read back as it was; anything else is refused.
func TestParseCard(t *testing.T) {
	buildShapes(localization.NewNynorskLocalization("C", "dur"))
	for k := range shapes {
		for i := range shapes[k] {
			for st := style(0); st < styleCount; st++ {
				for _, bass := range []bool{false, true} {
					want := card{kind(k), i, st, bass,
						kind(k) == kindDegree && bass}
					got, ok := parseCard(want.id())
					if !ok || got != want {
						t.Fatalf("%q read as %v %v",
							want.id(), got, ok)
					}
				}
			}
		}
	}
	for _, bad := range []string{"", "1", "1/2", "1/2/", "1/2/3/4", "1/2/3/f/f", "0/0/0/g", "a/1/1", "0/0/x", "-1/0/0", "0/999/0"} {
		if _, ok := parseCard(bad); ok {
			t.Errorf("%q was read as a card", bad)
		}
	}
}

// A rhythm card's id is read back as it was, one hand or two.
func TestRhythmCard(t *testing.T) {
	for _, bars := range [][2][]int{
		{{cellTa, cellTaka, cellTaka, cellTa}},
		{{cellTaka, cellTa, cellTaa}, {cellTa, cellTa, cellTa, cellTa}},
	} {
		id := rhythmCardID(6, bars)
		st, got, ok := parseRhythmCard(id)
		if !ok || st != 6 || !usable(id) ||
			!sameBar(got[handR], bars[handR]) ||
			!sameBar(got[handL], bars[handL]) {
			t.Fatalf("%q read as %d %v %v", id, st, got, ok)
		}
	}
	if _, _, ok := parseRhythmCard("r/99/0"); ok {
		t.Fatal("a stage that does not exist was read")
	}
}
