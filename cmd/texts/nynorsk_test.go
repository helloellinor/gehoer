package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"gehoer/internal/localization"
)

// shared are the words that nynorsk has too, and that are right in the
// other language: names, signs, syllables, and words spelled alike. A word
// is added here only when it is meant.
var shared = map[string][]string{
	"en": strings.Fields("a c d e f g i:I android app at bokmål bonus " +
		"for full gehør hand hi ipad iphone jackpot logo mac maj major " +
		"mb minor no over passkey per piano s safari same seven sharp flat " +
		"smart start sus tempo time to tone ta ka da"),
	"fr": strings.Fields("a c d e s android bokmål bonus du gehør ipad " +
		"iphone installer jackpot les logo mac major minor safari seven " +
		"sharp flat sus tempo ta ka da ti ki"),
	// «rette» is «riktige» in the word list, and right as it stands
	"nb": {"rette"},
}

// leftInNynorsk are the words of a text that are nynorsk where the
// language is another. nynorsk holds every word of the nynorsk texts.
// Bokmål shares most of them: there it is a word that bokmål's own word
// list would have changed.
func leftInNynorsk(lang, text string, nynorsk map[string]bool) []string {
	var left []string
	for _, w := range wordsOf(text) {
		low := strings.ToLower(w)
		wrong := nynorsk[low]
		if lang == "nb" {
			wrong = localization.Bokmal.Tr(low) != low
		}
		if wrong && !slices.Contains(shared[lang], low) &&
			!slices.Contains(shared[lang], low+":"+w) {
			left = append(left, w)
		}
	}
	return left
}

// wordsOf are the words of s, as they are written.
func wordsOf(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r)
	})
}

// isName reports whether the text is a name for the program, which nobody
// reads: a picture's, «heim.logo.ståande», a recording's, or a piece of
// the game's name.
func isName(key string) bool {
	name, _, _ := strings.Cut(key, " ")
	return !strings.Contains(key, " ") &&
		strings.Contains(strings.TrimRight(key, "."), ".") ||
		key == "Nivå-ord" || key == "ehør" || key == "ærs" ||
		slices.Contains([]string{"fall2", "komma", "rim"}, name) &&
			strings.TrimSpace(key) == name
}

// signInTexts are the texts of the page where an app is signed in, which
// the server has itself, with a list of its own.
func signInTexts(t *testing.T) []entry {
	const page = "cmd/server/apppage/page.js"
	b, err := os.ReadFile(filepath.Join("..", "..", page))
	if err != nil {
		t.Fatal(err)
	}
	_, list, _ := strings.Cut(string(b), "const TEXTS = {")
	list, _, _ = strings.Cut(list, "\n};")
	in := map[string]map[string]string{}
	for _, g := range signInListRe.FindAllStringSubmatch(list, -1) {
		in[g[1]] = map[string]string{}
		for _, text := range signInTextRe.FindAllStringSubmatch(g[2],
			-1) {
			in[g[1]][text[1]] = text[2]
		}
	}
	var out []entry
	for name, nn := range in["nn"] {
		e := entry{page, nn, nn, in["nb"][name], in["en"][name],
			in["fr"][name]}
		if e.nb == "" || e.en == "" || e.fr == "" {
			t.Errorf("%s: «%s» is not in every language", page, nn)
		}
		out = append(out, e)
	}
	if len(out) == 0 {
		t.Fatalf("no texts are read from %s", page)
	}
	return out
}

var (
	signInListRe = regexp.MustCompile(`(?s)(nn|nb|en|fr): \{(.*?)\}`)
	signInTextRe = regexp.MustCompile(`(\w+): "([^"]*)"`)
)

// No text of the game or the web pages has a nynorsk word left in another
// language. They are shown whole, so the word lists never see them.
func TestNoNynorskLeft(t *testing.T) {
	texts, err := readLocalization(
		filepath.Join("..", "..", localizationFile))
	if err != nil {
		t.Fatal(err)
	}
	if len(texts) == 0 {
		t.Fatal("no texts are read")
	}
	texts = append(texts, signInTexts(t)...)
	nynorsk := map[string]bool{}
	for _, e := range texts {
		for _, w := range wordsOf(e.key + " " + e.nn) {
			nynorsk[strings.ToLower(w)] = true
		}
	}
	for _, e := range texts {
		if isName(e.key) {
			continue
		}
		for lang, text := range map[string]string{
			"nb": e.nb, "en": e.en, "fr": e.fr} {
			// «komma» before a text names its recording
			text = strings.TrimPrefix(text, "komma ")
			// hard, in French; alone it is nynorsk for major
			text = strings.ReplaceAll(text, "plus dur", "plus")
			for _, w := range leftInNynorsk(lang, text, nynorsk) {
				t.Errorf("%s, %s: «%s» in «%s»", e.section, lang, w,
					text)
			}
		}
	}
}

// The words that slipped by are told of, and those that are right are not.
func TestLeftInNynorsk(t *testing.T) {
	nynorsk := map[string]bool{"i": true, "å": true, "saman": true}
	for _, c := range []struct{ lang, text, want string }{
		{"en", "Major and minor i harmonic", "i"},
		{"en", "Learn å read", "å"},
		{"en", "Passed. I never doubted it.", ""},
		{"fr", "Majeur i mineur", "i"},
		{"nb", "Begge hender saman", "saman"},
		{"nb", "Lær å lese i dur", ""},
	} {
		got := strings.Join(leftInNynorsk(c.lang, c.text, nynorsk), " ")
		if got != c.want {
			t.Errorf("%s «%s»: %q, want %q", c.lang, c.text, got,
				c.want)
		}
	}
}
