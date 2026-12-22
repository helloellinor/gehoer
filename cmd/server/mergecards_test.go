package main

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

type cards = map[string]fsrs.Card

// cardsFile is kort.json as the game writes it.
func cardsFile(t *testing.T, c cards) string {
	t.Helper()
	data, err := json.MarshalIndent(map[string]any{"cards": c}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// mergedCards merges two cards files and reads the result again.
func mergedCards(t *testing.T, a, b string) map[string]card {
	t.Helper()
	fa, errA := readCards(a)
	fb, errB := readCards(b)
	if errA != nil || errB != nil {
		t.Fatal(errA, errB)
	}
	fa.cards = mergeCards(fa.cards, fb.cards)
	content, err := fa.write()
	if err != nil {
		t.Fatal(err)
	}
	merged, err := readCards(content)
	if err != nil {
		t.Fatal(err)
	}
	return merged.cards
}

// The example at the top of mergecards.go, graded by FSRS itself: wrong
// on the phone at 10:00, right on the laptop at 10:05.
func TestLatestReviewWins(t *testing.T) {
	ten := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	graded := func(at time.Time, r fsrs.Rating) fsrs.Card {
		scheduler := fsrs.NewFSRS(fsrs.DefaultParam())
		met := fsrs.NewCard(ten.AddDate(0, 0, -1))
		info, err := scheduler.Next(met, at, r)
		if err != nil {
			t.Fatal(err)
		}
		return info.Card
	}
	wrong := graded(ten, fsrs.Again)
	right := graded(ten.Add(5*time.Minute), fsrs.Good)
	fresh := fsrs.NewCard(ten.Add(time.Hour)) // never reviewed

	phone := cardsFile(t, cards{
		"0/7/0": wrong, "0/4/0": right, "0/1/0": fresh})
	laptop := cardsFile(t, cards{
		"0/7/0": right, "0/4/0": fresh, "0/2/0": fresh})
	want := cards{
		"0/7/0": right, // the later review
		"0/4/0": right, // a review before none
		"0/1/0": fresh, // on one device only
		"0/2/0": fresh,
	}
	if !right.Due.After(wrong.Due) {
		t.Error("the example says the wrong one is due sooner")
	}
	for _, o := range [][2]string{{phone, laptop}, {laptop, phone}} {
		got := mergedCards(t, o[0], o[1])
		if len(got) != len(want) {
			t.Errorf("%d cards, want %d", len(got), len(want))
		}
		for id, w := range want {
			g := got[id]
			if !g.Due.Equal(w.Due) ||
				!g.LastReview.Equal(w.LastReview) {
				t.Errorf("card %s: %+v, want %+v",
					id, g.Card, w)
			}
		}
	}
}

// Cards of the same time are told apart the same way in either order.
func TestCardTies(t *testing.T) {
	at := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	base := fsrs.Card{LastReview: at, Reps: 3, Due: at.AddDate(0, 0, 4)}
	more, sooner, other := base, base, base
	more.Reps = 4
	sooner.Due = at.AddDate(0, 0, 2)
	other.Stability = 1
	for name, want := range map[string]fsrs.Card{
		"more reviews":    more,
		"the sooner date": sooner,
		"the text":        other,
	} {
		keep := cardsFile(t, cards{"0/1/0": want})
		drop := cardsFile(t, cards{"0/1/0": base})
		for _, o := range [][2]string{{keep, drop}, {drop, keep}} {
			got := mergedCards(t, o[0], o[1])["0/1/0"].Card
			if got != want {
				t.Errorf("%s: kept %+v, want %+v",
					name, got, want)
			}
		}
	}
}

// What a newer game writes in the file or a card is still there.
func TestUnknownCardFieldsSurvive(t *testing.T) {
	const content = `{"cards":{"0/1/0":{"Reps":1,"Later":[1, 2]}},` +
		`"future":{"x":1}}`
	f, err := readCards(content)
	if err != nil {
		t.Fatal(err)
	}
	written, err := f.write()
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Cards  map[string]struct{ Later []int }
		Future struct{ X int }
	}
	if err := json.Unmarshal([]byte(written), &got); err != nil {
		t.Fatal(err)
	}
	later := fmt.Sprint(got.Cards["0/1/0"].Later)
	if later != "[1 2]" || got.Future.X != 1 {
		t.Errorf("lost something: %s", written)
	}
}

func TestDamagedCards(t *testing.T) {
	for _, content := range []string{"", "null", "[]", `{"cards":`,
		`{"cards":[]}`, `{"cards":{"0/1/0":{"Reps":"x"}}}`} {
		if _, err := readCards(content); err == nil {
			t.Errorf("%q was read", content)
		}
	}
	for _, content := range []string{"{}", `{"cards":null}`} {
		if _, err := readCards(content); err != nil {
			t.Errorf("%q: %v", content, err)
		}
	}
}
