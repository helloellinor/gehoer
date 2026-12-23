package game

import (
	"testing"
	"time"

	"gehoer/internal/drill"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

func TestCardsAndStatistics(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	drill.BuildShapes()

	c := drill.LoadCards()
	fifthUp := drill.Card{Kind: drill.KindInterval, Shape: drill.Perf5}
	octaveUp := drill.Card{Kind: drill.KindInterval, Shape: drill.Octave}
	bassFifth := drill.Card{Kind: drill.KindInterval, Shape: drill.Perf5, Bass: true}
	c.Introduce(fifthUp)
	c.Introduce(octaveUp)
	c.Introduce(fifthUp) // twice is still one card
	if len(c.Cards) != 2 {
		t.Fatalf("want 2 cards, got %d", len(c.Cards))
	}
	if n := c.DueCount(time.Now()); n != 2 {
		t.Fatalf("new cards should be due at once, got %d due", n)
	}
	if got := c.Known(drill.KindInterval, false, false); len(got) != 2 || got[0] != drill.Perf5 || got[1] != drill.Octave {
		t.Fatalf("known = %v", got)
	}
	// the bass clef has cards of its own, and choices of its own
	c.Introduce(bassFifth)
	if len(c.Cards) != 3 || c.DueCount(time.Now()) != 3 {
		t.Fatalf("a fifth in the bass clef should be a card of its own: %d cards", len(c.Cards))
	}
	if got := c.Known(drill.KindInterval, true, false); len(got) != 1 || got[0] != drill.Perf5 {
		t.Fatalf("known in the bass clef = %v", got)
	}
	c.Review(bassFifth.ID(), fsrs.Good)
	c.Review(bassFifth.ID(), fsrs.Good)
	if n := c.DueCount(time.Now()); n != 2 {
		t.Fatalf("the bass card reviewed, the treble cards still due: %d due", n)
	}
	delete(c.Cards, bassFifth.ID())

	fifth := fifthUp.ID()
	again := c.Review(fifth, fsrs.Again)
	if d := time.Until(again); d <= 0 || d > 5*time.Minute {
		t.Fatalf("a wrong answer should come back within minutes, got %v", d)
	}
	octave := octaveUp.ID()
	c.Review(octave, fsrs.Good)
	later := c.Review(octave, fsrs.Good)
	if time.Until(later) < 12*time.Hour {
		t.Fatalf("two right answers should push the card at least a day away, got %v", time.Until(later))
	}
	if n := c.DueCount(time.Now()); n != 0 {
		t.Fatalf("nothing should be due right after reviewing, got %d", n)
	}

	// the cards survive a restart
	if again := drill.LoadCards(); len(again.Cards) != 2 || !again.Cards[octave].Due.Equal(later) {
		t.Fatalf("cards were not saved and loaded intact")
	}

	// three fifths, two of them heard as octaves
	c.Log(drill.AnswerRecord{Time: time.Now(), Kind: int(drill.KindInterval), Shape: drill.Perf5, Chosen: drill.Octave, Style: int(drill.StyleUp), Root: 32})
	c.Log(drill.AnswerRecord{Time: time.Now(), Kind: int(drill.KindInterval), Shape: drill.Perf5, Chosen: drill.Octave, Style: int(drill.StyleTogether), Root: 33})
	c.Log(drill.AnswerRecord{Time: time.Now(), Kind: int(drill.KindInterval), Shape: drill.Perf5, Chosen: drill.Perf5, Style: int(drill.StyleUp), Root: 28})
	st := c.Statistics()
	if st.Answers != 3 || st.Wrong != 2 || st.Asked[drill.Perf5] != 3 ||
		st.Mixed[drill.Perf5][drill.Octave] != 2 {
		t.Fatalf("statistics = %+v", st)
	}
}

// Every id a card writes is read back as it was; anything else is refused.
func TestParseCard(t *testing.T) {
	drill.BuildShapes()
	for k := range drill.Shapes {
		for i := range drill.Shapes[k] {
			for st := drill.Style(0); st < drill.StyleCount; st++ {
				for _, bass := range []bool{false, true} {
					kd := drill.Kind(k)
					c := kd == drill.KindDegree && bass
					want := drill.Card{Kind: kd, Shape: i,
						Style: st, Bass: bass,
						Circle: c}
					got, ok := drill.ParseCard(want.ID())
					if !ok || got != want {
						t.Fatalf("%q read as %v %v",
							want.ID(), got, ok)
					}
				}
			}
		}
	}
	for _, bad := range []string{"", "1", "1/2", "1/2/", "1/2/3/4", "1/2/3/f/f", "0/0/0/g", "a/1/1", "0/0/x", "-1/0/0", "0/999/0"} {
		if _, ok := drill.ParseCard(bad); ok {
			t.Errorf("%q was read as a card", bad)
		}
	}
}
