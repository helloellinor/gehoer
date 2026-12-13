package game

import (
	"strings"
	"testing"

	"gehoer/internal/localization"
)

// norwegianWords give a text away as not yet put into English.
var norwegianWords = []string{
	"og", "ein", "eit", "du", "er", "no", "dei", "på", "til", "ikkje",
	"kva", "frå", "med", "som", "det", "deg", "rad", "eg", "nær",
}

// stillNorwegian names what in s is not English.
func stillNorwegian(s string) string {
	if strings.ContainsAny(s, "æøåÆØÅ") {
		return "æøå"
	}
	for _, w := range strings.Fields(strings.ToLower(s)) {
		w = strings.Trim(w, ".,!?:;|<")
		for _, n := range norwegianWords {
			if w == n {
				return n
			}
		}
	}
	return ""
}

// TestEnglish: every name, lesson and voice line comes out in English.
func TestEnglish(t *testing.T) {
	buildShapes(localization.NewNynorskLocalization("C", "dur"))
	was := langName()
	defer setLang(was)
	setLang("english")
	var texts []string
	ps := buildPrograms()
	// home cards and their headings
	for _, g := range buildGroups(ps) {
		texts = append(texts, g.Title, g.About)
		texts = append(texts, g.Headings...)
	}
	for _, p := range ps {
		texts = append(texts, p.Title, p.About)
		for _, l := range p.Lessons {
			texts = append(texts, l.Title)
		}
	}
	for k := range shapes {
		for _, s := range shapes[k] {
			texts = append(texts, s.name)
		}
	}
	for _, s := range texts {
		if w := stillNorwegian(tr(s)); w != "" {
			t.Errorf("%q → %q: %s", s, tr(s), w)
		}
	}
	for _, l := range VoiceLines() {
		slug, said, _ := strings.Cut(l, "\t")
		if !strings.HasPrefix(slug, "en-") {
			continue
		}
		if w := stillNorwegian(said); w != "" {
			t.Errorf("voice %s: %q: %s", slug, said, w)
		}
	}
}
