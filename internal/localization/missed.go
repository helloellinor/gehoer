package localization

import (
	"slices"
	"strings"
)

// A word that the word list does not have is shown in nynorsk, and nothing
// tells of it. The tests ask to be told (OnMissedWords); OnMissedFrench
// does the same for French, which has no list.

// sameWords are the words that are right as they stand, and so are in no
// list: in both languages, and in bokmål alone.
var sameWords = map[*Language][]string{
	English: {"alfa", "tt", "ta", "ka", "english", "nynorsk",
		"major", "minor"},
	Bokmal: {"alfa", "tt", "ta", "ka", "english", "nynorsk",
		"konto", "kvintsirkel", "lokrisk", "musikant", "pause", "perfekt",
		"prosent", "risting", "samling", "soleklart", "stemme",
		"stjerner", "sublim", "tonestige", "tonetrinn", "venstre"},
}

// missed is who is told, and what is known not to be missed. Only the tests
// set it.
var missed *missedWords

type missedWords struct {
	f func(l *Language, text, word string)
	// made are the texts already in the language, as plain gives them.
	// Some are turned twice, and a long one piece by piece, as it is
	// broken into lines.
	made map[*Language]map[string]bool
	// own are the words of the language's own texts. For English those
	// that are nynorsk too are left out: «no».
	own map[*Language]map[string]bool
}

// OnMissedWords has f told of each word shown in nynorsk where the language
// is English or bokmål; nil for nobody.
func OnMissedWords(f func(l *Language, text, word string)) {
	missed = nil
	for _, l := range []*Language{Bokmal, English} {
		l.cache = map[string]string{}
	}
	if f == nil {
		return
	}
	m := &missedWords{f, map[*Language]map[string]bool{},
		map[*Language]map[string]bool{}}
	for l, list := range map[*Language]map[string]string{
		Bokmal: toBokmal, English: toEnglish} {
		m.made[l], m.own[l] = map[string]bool{}, map[string]bool{}
		for _, texts := range []map[string]string{l.whole, list} {
			for _, text := range texts {
				m.made[l][plain(text)] = true
				for _, w := range wordsIn(text) {
					m.own[l][w] = true
				}
			}
		}
	}
	for _, texts := range []map[string]string{English.whole, toEnglish} {
		for text := range texts {
			for _, w := range wordsIn(text) {
				delete(m.own[English], w)
			}
		}
	}
	missed = m
}

// tell tells of the words left in text, which became made.
func (m *missedWords) tell(l *Language, text, made string, left []string) {
	// these name a recording (the voice package), and are not shown
	if strings.HasPrefix(text, "fall2 ") ||
		strings.HasPrefix(text, "komma ") ||
		strings.Contains(text, " | ") {
		return
	}
	if isCap(text) {
		return
	}
	again := m.pieceOfMade(l, text)
	m.made[l][plain(made)] = true
	if again {
		return
	}
	for _, w := range left {
		if !m.own[l][w] && !slices.Contains(sameWords[l], w) &&
			!l.isSign(w) {
			m.f(l, text, w)
		}
	}
}

// isCap reports whether the text is one of the lone capitals the game writes:
// the key that gives an answer, «T», with the interval's number after it,
// «V 2», or the hands that strike, «S».
func isCap(text string) bool {
	letter, number, _ := strings.Cut(text, " ")
	return len(letter) == 1 && strings.Contains("JMSTV", letter) &&
		strings.Trim(number, "0123456789") == ""
}

// isSign reports whether the word is a sign and no word of a language: a
// tone's name, a key on the keyboard, a short name with a number, «sus4»,
// or in bokmål a key's name, «e-moll».
func (l *Language) isSign(word string) bool {
	_, tone := l.AllNoteNames()[word]
	return tone || word == "esc" ||
		strings.ContainsAny(word, "0123456789") ||
		l == Bokmal && (strings.HasSuffix(word, "-dur") ||
			strings.HasSuffix(word, "-moll"))
}

// pieceOfMade reports whether text is a text already in the language l, or
// more than one word of one. One word alone may be nynorsk, though English
// has it too: «no».
func (m *missedWords) pieceOfMade(l *Language, text string) bool {
	text = plain(text)
	if !strings.Contains(text, " ") {
		return false
	}
	for whole := range m.made[l] {
		if strings.Contains(" "+whole+" ", " "+text+" ") {
			return true
		}
	}
	return false
}

// firstWord is the word s begins with.
func firstWord(s string) string {
	if end := strings.IndexFunc(s, func(r rune) bool {
		return !inWord(r)
	}); end >= 0 {
		return s[:end]
	}
	return s
}

// wordsIn are the words of s, in lower case.
func wordsIn(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !inWord(r)
	})
}

// plain is s as its words alone, in lower case with a space between.
func plain(s string) string { return strings.Join(wordsIn(s), " ") }
