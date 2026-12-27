package main

import (
	"testing"

	"gehoer/internal/localization"
)

// The names are worked out from the number, and where there is none from
// the language of the game.
func TestOneNamePerTone(t *testing.T) {
	type round struct {
		tone, typed  string
		midi, played int
		want, wrote  string
	}
	for _, c := range []struct {
		what   string
		rounds []round
	}{
		{"Norwegian, with numbers", []round{
			{"b", "h", 58, 0, "b", "h"},
			{"h", "b", 59, 0, "h", "b"},
			{"giss", "", 68, 0, "ass", ""},
			{"c", "b", 60, 0, "c", "b"},
		}},
		{"English, with numbers", []round{
			{"c", "b", 60, 0, "c", "h"}, // the next one tells
			{"b", "bb", 59, 0, "h", "b"},
			{"bb", "b", 58, 0, "b", "h"},
			{"f#", "gb", 66, 0, "fiss", "fiss"},
		}},
		{"French", []round{
			{"sib", "si", 58, 0, "b", "h"},
			{"fa#", "", 66, 0, "fiss", ""},
			{"ré", "re", 62, 0, "d", "d"},
			{"do", "la", 0, 0, "c", "a"},
		}},
		{"old lines, Norwegian", []round{
			{"b", "a", 0, 0, "b", "a"},
			{"fiss", "fis", 0, 0, "fiss", "fis"},
			{"es", "h", 0, 0, "ess", "h"},
		}},
		{"old lines, English", []round{
			{"b", "a", 0, 0, "h", "a"},
			{"eb", "b", 0, 0, "ess", "h"},
		}},
		{"nothing tells", []round{
			{"b", "a", 0, 0, "b", "a"},
		}},
		{"the language is changed", []round{
			{"h", "b", 59, 0, "h", "b"},
			{"f#", "f", 66, 0, "fiss", "f"},
			{"d", "b", 62, 0, "d", "h"},
		}},
		{"played on the piano", []round{
			{"c", "b", 60, 71, "c", "h"},
			{"c", "b", 60, 70, "c", "b"},
		}},
	} {
		var rounds []toneRound
		for _, r := range c.rounds {
			rounds = append(rounds, toneRound{Tone: r.tone,
				Typed: r.typed, Midi: r.midi, Played: r.played})
		}
		for i, got := range inNorwegian(rounds) {
			want := c.rounds[i]
			if got.Tone != want.want || got.Typed != want.wrote {
				t.Errorf("%s: %s, answered %s: %s and %s, "+
					"want %s and %s", c.what, want.tone,
					want.typed, got.Tone, got.Typed,
					want.want, want.wrote)
			}
		}
	}
}

// Every name of the game's is known, and has the key the game gives it.
func TestNoteKeys(t *testing.T) {
	for _, l := range []struct {
		language *localization.Language
		keys     noteKeys
	}{
		{localization.Nynorsk, norwegianKeys},
		{localization.English, englishKeys},
		{localization.French, frenchKeys},
	} {
		for name := range l.language.AllNoteNames() {
			if _, ok := l.keys[name]; !ok {
				t.Errorf("%s has no key", name)
			}
		}
		for key := range 12 {
			name := l.language.PitchName(key)
			if got := l.keys[name]; got != key {
				t.Errorf("%s is %d, want %d", name, got, key)
			}
		}
	}
}
