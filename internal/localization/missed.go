package localization

import "strings"

// A word that the word list does not have is shown in nynorsk, and nothing
// tells of it. The tests ask to be told (OnMissedWords); OnMissedFrench
// does the same for French, which has no list.

// missed is who is told, and what is known not to be missed. Only the tests
// set it.
var missed *missedWords

type missedWords struct {
	f func(l *Language, text, word string)
	// made are the texts already in the language: some are turned twice
	made map[*Language]map[string]bool
	// bokmal are the words of bokmål's own texts. Many are the same in
	// nynorsk, and need no line in its list.
	bokmal map[string]bool
}

// OnMissedWords has f told of each word shown in nynorsk where the language
// is English, or bokmål and the word is in none of its texts; nil for
// nobody.
func OnMissedWords(f func(l *Language, text, word string)) {
	missed = nil
	for _, l := range []*Language{Bokmal, English} {
		l.cache = map[string]string{}
	}
	if f == nil {
		return
	}
	m := &missedWords{f, map[*Language]map[string]bool{},
		map[string]bool{}}
	for _, l := range []*Language{Bokmal, English} {
		m.made[l] = map[string]bool{}
		for _, text := range l.whole {
			m.made[l][text] = true
		}
	}
	for _, texts := range []map[string]string{Bokmal.whole, toBokmal} {
		for _, text := range texts {
			for _, w := range wordsIn(text) {
				m.bokmal[w] = true
			}
		}
	}
	missed = m
}

// tell tells of the words left in text, which became made.
func (m *missedWords) tell(l *Language, text, made string, left []string) {
	again := m.made[l][text]
	m.made[l][made] = true
	if again {
		return
	}
	for _, w := range left {
		if l == Bokmal && m.bokmal[w] {
			continue
		}
		m.f(l, text, w)
	}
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
