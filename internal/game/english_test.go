package game

import (
	"strings"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/praise"
	"gehoer/internal/voice"
)

// The count of signs on the circle of fifths reads as English does:
// one sharp, three sharps, two flats.
func TestSignsInEnglish(t *testing.T) {
	want := map[int]string{0: "none", 1: "1 sharp", 3: "3 sharps",
		-1: "1 flat", -2: "2 flats", -5: "5 flats"}
	for n, w := range want {
		got := localization.English.Tr(signsLabel(n))
		if got != w {
			t.Errorf("%d signs: %q, want %q", n, got, w)
		}
	}
}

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
	drill.BuildShapes(localization.NewNynorskLocalization("C", "dur"))
	var texts []string
	ps := drill.BuildPrograms()
	// home cards and their headings
	for _, g := range drill.BuildGroups(ps) {
		texts = append(texts, g.Title, g.About)
		texts = append(texts, g.Headings...)
	}
	for _, p := range ps {
		texts = append(texts, p.Title, p.About)
		for _, l := range p.Lessons {
			texts = append(texts, l.Title)
		}
	}
	for k := range drill.Shapes {
		for _, s := range drill.Shapes[k] {
			texts = append(texts, s.Name)
		}
	}
	for _, s := range texts {
		en := localization.English.Tr(s)
		if w := stillNorwegian(en); w != "" {
			t.Errorf("%q → %q: %s", s, en, w)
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

// No line the voice says, and shows, ends with a period after its own
// end mark: «Endeleg!», never «Endeleg!.» (Sak 265).
func TestPunctuation(t *testing.T) {
	for _, l := range []*localization.Language{localization.Nynorsk,
		localization.Bokmal, localization.English} {
		ranks := praise.RankNames
		for _, k := range voice.Texts(l, ranks, blitzLadder) {
			for _, w := range voice.SpokenOf(k, ranks) {
				shown := l.Tr(voice.ShownAs(w))
				for _, s := range []string{w, shown} {
					if strings.Contains(s, "!.") ||
						strings.Contains(s, "?.") ||
						strings.Contains(s, "….") {
						t.Errorf("%q: %q", k, s)
					}
				}
			}
		}
	}
	// lines said that are not in voice.Texts, as the boards'
	// (scoreboard.go)
	for _, k := range []string{"Ein gong til?", "Vidare til korta?",
		"Ferdig for no.", "Du treng 80 %.", "Kjapp deg!", "Kvint"} {
		for _, s := range voice.SpokenOf(k, praise.RankNames) {
			bad := strings.Contains(s, "!.") ||
				strings.Contains(s, "?.") ||
				strings.HasSuffix(s, "..") ||
				!strings.ContainsAny(s[len(s)-1:], ".!?")
			if bad {
				t.Errorf("%q: %q", k, s)
			}
		}
	}
}
