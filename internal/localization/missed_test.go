package localization

import (
	"slices"
	"testing"
)

// The words on the map of mix-ups and under the months' chart stood in
// nynorsk in English: a word the list does not have is shown as it is.
func TestStatisticsWords(t *testing.T) {
	for _, w := range []struct{ nn, nb, en, fr string }{
		{"svara", "svart", "answered", "répondu"},
		{"spelt", "spilt", "played", "joué"},
		{"no", "nå", "now", "maintenant"},
		{"i dag", "i dag", "today", "aujourd’hui"},
	} {
		for l, want := range map[*Language]string{Bokmal: w.nb,
			English: w.en, French: w.fr} {
			if got := l.Tr(w.nn); got != want {
				t.Errorf("«%s» in %s: «%s», want «%s»", w.nn,
					l.Label, got, want)
			}
		}
	}
	// a lesson with its program and number before it (exercise_mac.go)
	const lesson = "Tonetrinn 7: Alle sju i fleire toneartar"
	for l, want := range map[*Language]string{
		Bokmal:  "Tonetrinn 7: Alle sju i flere tonearter",
		English: "Scale degrees 7: All seven in several keys",
	} {
		if got := l.Tr(lesson); got != want {
			t.Errorf("%s: «%s», want «%s»", l.Label, got, want)
		}
	}
	// English words of the same letters are left alone
	if got := English.Tr("No cards yet"); got != "No cards yet" {
		t.Errorf("English is turned once more: «%s»", got)
	}
}

// OnMissedWords tells of the words left in nynorsk, and of no others.
func TestMissedWords(t *testing.T) {
	var got []string
	OnMissedWords(func(l *Language, _, word string) {
		got = append(got, l.Name+" "+word)
	})
	defer OnMissedWords(nil)
	English.Tr("svara kattepus 3")
	English.Tr(English.Tr("Spel om att")) // turned twice
	Bokmal.Tr("tone kattepus")            // «tone» is bokmål too
	English.Tr("dur i moll")              // one letter is a word too
	want := []string{"english kattepus", "bokmål kattepus",
		"english i"}
	if !slices.Equal(got, want) {
		t.Errorf("told of %q, want %q", got, want)
	}
}
