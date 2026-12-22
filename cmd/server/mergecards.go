package main

// Merging the cards of two devices on one account (kort.json,
// drill.CardStore). Nothing calls this yet, as in mergelogs.go.
//
// A card is one thing to know by ear, and when it is due again. Its
// state can't be worked out from the answer log: the log does not say
// which answers were Kvintsirkel cards, and has no rhythm answers. So
// the card itself is chosen, and of two the one reviewed last:
//
//	phone    wrong at 10:00, due again in ten minutes
//	laptop   right at 10:05, due again in some days
//	merged   the laptop's
//
// The phone's answer is still in the log. What is lost is only its
// weight in the card's date, and the next review sets that anew. The
// sooner of the two dates would be no safer: a device that has lain
// still has old dates, always the sooner, and would make every card
// practised on the other one due again.

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// cardFile is kort.json. What is in it and in the cards is kept as it
// was written, so that something a newer game puts there, unknown to
// this server, is not lost.
type cardFile struct {
	fields map[string]json.RawMessage // all but the cards
	cards  map[string]card
}

type card struct {
	fsrs.Card
	written string // the card as it was written, without spaces
}

// readCards reads kort.json; an error means that the file is damaged,
// and the game would not be able to read it either.
func readCards(content string) (cardFile, error) {
	f := cardFile{cards: map[string]card{}}
	if err := json.Unmarshal([]byte(content), &f.fields); err != nil {
		return f, err
	}
	if f.fields == nil {
		return f, errors.New("no cards file, but null")
	}
	var written map[string]json.RawMessage
	if raw, ok := f.fields["cards"]; ok {
		if err := json.Unmarshal(raw, &written); err != nil {
			return f, err
		}
	}
	delete(f.fields, "cards")
	for id, raw := range written {
		var c card
		if err := json.Unmarshal(raw, &c.Card); err != nil {
			return f, err
		}
		var b bytes.Buffer
		if err := json.Compact(&b, raw); err != nil {
			return f, err
		}
		c.written = b.String()
		f.cards[id] = c
	}
	return f, nil
}

// laterCard orders two states of a card by which to keep: the one
// reviewed last; a card never reviewed has no time and gives way to any
// that is. Two of the same time, or neither reviewed, are told apart by
// the reviews they have had, then the sooner date, and at last by their
// text, only so that the order the devices come in never matters.
func laterCard(a, b card) int {
	return cmp.Or(
		a.LastReview.Compare(b.LastReview),
		cmp.Compare(a.Reps, b.Reps),
		b.Due.Compare(a.Due),
		cmp.Compare(a.written, b.written),
	)
}

// mergeCards takes every card that either device has, and of a card
// that both have the one to keep.
func mergeCards(a, b map[string]card) map[string]card {
	merged := make(map[string]card, max(len(a), len(b)))
	for id, c := range a {
		merged[id] = c
	}
	for id, c := range b {
		if other, both := merged[id]; !both || laterCard(c, other) > 0 {
			merged[id] = c
		}
	}
	return merged
}

// write is the file again, laid out as the game writes it.
func (f cardFile) write() (string, error) {
	file := map[string]any{}
	for name, value := range f.fields {
		file[name] = value
	}
	cards := make(map[string]json.RawMessage, len(f.cards))
	for id, c := range f.cards {
		cards[id] = json.RawMessage(c.written)
	}
	file["cards"] = cards
	data, err := json.MarshalIndent(file, "", "  ")
	return string(data), err
}
