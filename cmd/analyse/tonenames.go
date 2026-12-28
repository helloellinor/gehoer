package main

// One name for each tone, the Norwegian one.
//
// The game writes a tone's name as the player saw it, in the language it
// was set to. So the same key on the piano can be fiss or f#, and the
// same letter two keys:
//
//	midi 70   b in Norwegian   bb in English
//	midi 71   h in Norwegian   b  in English
//
// A French name, sib or si, is never one of theirs. So a French round
// tells by itself, and says nothing of the others.
//
// The number is the key itself, so the name is made anew from that. It is
// the usual one: fiss, also where the staff had g flat, for the line does
// not say which of the two it was.
//
// The oldest lines have no number, and what the player wrote has it only
// when it was played on the piano. Those are read as names, in the
// language that the round, or else those before it, show the game was in.

import (
	"gehoer/internal/gamut"
	"gehoer/internal/localization"
)

// noteKeys is the key of each name in a language, counted from C: 0 to
// 11.
type noteKeys map[string]int

var norwegianKeys, englishKeys, frenchKeys = keysOf(localization.Nynorsk),
	keysOf(localization.English), keysOf(localization.French)

// tongues are the languages with names of their own (bokmål has nynorsk's),
// each with its names.
var tongues = []struct {
	language *localization.Language
	keys     noteKeys
}{
	{localization.Nynorsk, norwegianKeys},
	{localization.English, englishKeys},
	{localization.French, frenchKeys},
}

func keysOf(l *localization.Language) noteKeys {
	keys := noteKeys{}
	signs := map[string]int{"flat": -1, "": 0, "sharp": 1}
	for letter := range 7 {
		white := gamut.NaturalMidi(gamut.MiddleC + letter)
		for sign, up := range signs {
			for _, name := range l.NoteNames(letter, sign) {
				keys[name] = (white + up) % 12
			}
		}
	}
	return keys
}

// has reports whether the name is one in the language, for the tone with
// this midi number if there is one.
func (k noteKeys) has(name string, midi int) bool {
	key, ok := k[name]
	return ok && (midi == 0 || key == midi%12)
}

// lettered reports whether the names are letters, as in Norwegian and
// English. A round that does not tell its language is in one of those.
func (k noteKeys) lettered() bool {
	_, ok := k["c"]
	return ok
}

// norwegian is the usual Norwegian name of a tone called so in the
// language. What is no whole name, as when the player was wrong at the
// first letters, stays as it is.
func (k noteKeys) norwegian(name string) string {
	if key, ok := k[name]; ok {
		return localization.Nynorsk.PitchName(key)
	}
	return name
}

// languageOf is the names of the language the game was set to in a round,
// nil when the round does not tell: a c is a c in Norwegian and English.
func languageOf(r toneRound) noteKeys {
	var by, typed []noteKeys // those the tone fits, and what was typed
	for _, t := range tongues {
		if t.keys.has(r.Tone, r.Midi) {
			by = append(by, t.keys)
		}
	}
	if len(by) == 1 {
		return by[0]
	}
	for _, t := range tongues {
		fits := len(by) == 0 || t.keys.has(r.Tone, r.Midi)
		if fits && t.language.IsNamePrefix(r.Typed) {
			typed = append(typed, t.keys)
		}
	}
	if len(typed) == 1 {
		return typed[0]
	}
	return nil
}

// inNorwegian gives a player's rounds with the tones, and what was
// answered, called by their usual Norwegian names.
func inNorwegian(rounds []toneRound) []toneRound {
	language := norwegianKeys
	for _, r := range rounds { // the first ones are as the first that tells
		if l := languageOf(r); l.lettered() {
			language = l
			break
		}
	}
	out := make([]toneRound, 0, len(rounds))
	for _, r := range rounds {
		told := languageOf(r)
		if told.lettered() {
			language = told
		}
		if told == nil {
			told = language
		}
		r.Tone, r.Typed = told.norwegian(r.Tone),
			told.norwegian(r.Typed)
		if r.Midi > 0 {
			r.Tone = localization.Nynorsk.PitchName(r.Midi % 12)
		}
		if r.Played > 0 {
			r.Typed = localization.Nynorsk.PitchName(r.Played % 12)
		}
		out = append(out, r)
	}
	return out
}
