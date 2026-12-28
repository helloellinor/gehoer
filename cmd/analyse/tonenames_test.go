package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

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
		{"French between English", []round{
			{"b", "bb", 59, 0, "h", "b"},
			{"do", "si", 60, 0, "c", "h"},
			{"c", "b", 60, 0, "c", "h"},
		}},
		{"French first, then English", []round{
			{"do", "sib", 60, 0, "c", "b"},
			{"c", "b", 60, 0, "c", "h"},
			{"b", "b", 59, 0, "h", "h"},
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

// A bonus.jsonl from a game set to French is counted whole, with its
// tones among the Norwegian ones.
func TestFrenchRoundsCounted(t *testing.T) {
	var log strings.Builder
	at := time.Date(2025, 11, 4, 20, 0, 0, 0, time.UTC)
	add := func(tone, typed, result string, midi, played int) {
		at = at.Add(time.Minute)
		fmt.Fprintf(&log, `{"time":%q,"shape":4,"tone":%q,`+
			`"typed":%q,"result":%q,"midi":%d,"played":%d}`+"\n",
			at.Format(time.RFC3339), tone, typed, result, midi,
			played)
	}
	add("sib", "sib", "stjerne", 70, 0)
	add("sib", "sibémol", "sein", 70, 0) // the word written out
	add("sib", "si", "feil", 70, 0)
	add("sib", "", "hoppa", 70, 0)
	add("fa#", "fadiese", "stjerne", 66, 0) // without its accent
	add("solb", "fa#", "stjerne", 66, 66)   // on the piano
	add("ré", "do", "feil", 62, 60)
	add("ré", "r", "feil", 62, 0) // no whole name

	rounds, unread := parseLog[toneRound]([]byte(log.String()))
	if len(rounds) != 8 || unread != 0 {
		t.Fatalf("%d rounds read, %d not", len(rounds), unread)
	}
	tones, total := countTones(map[string][]toneRound{"kari": rounds})
	if total != (share{Right: 4, All: 8}) {
		t.Errorf("%+v right in all, want 4 of 8", total)
	}
	var got []string
	for _, n := range tones {
		got = append(got, fmt.Sprintf("%s %d %d %d %d %s", n.Name,
			n.Stars, n.Late, n.Wrong, n.Skipped, n.CommonWrong))
	}
	want := []string{"d 0 0 2 0 c", "b 1 1 1 1 h", "fiss 2 0 0 0 "}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Norwegian and English rounds are named as they were before the game
// had French, whatever the tone, its number and the answer.
func TestFrenchChangesNoOthers(t *testing.T) {
	all := tongues
	t.Cleanup(func() { tongues = all })
	letters := []*localization.Language{localization.Nynorsk,
		localization.English}
	typed := map[string]bool{"": true}
	for _, l := range letters {
		for name := range l.AllNoteNames() {
			for i := range name {
				typed[name[:i+1]] = true
			}
		}
	}
	for _, l := range letters {
		var rounds []toneRound
		for tone := range l.AllNoteNames() {
			for name := range typed {
				// no number, as in old lines, or its own
				rounds = append(rounds,
					toneRound{Tone: tone, Typed: name},
					toneRound{Tone: tone, Typed: name,
						Midi: 60 + keysOf(l)[tone]})
			}
		}
		tongues = all
		now := inNorwegian(rounds)
		tongues = all[:2] // without French
		for i, before := range inNorwegian(rounds) {
			if now[i] != before {
				t.Errorf("%+v: now %+v, before %+v",
					rounds[i], now[i], before)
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
