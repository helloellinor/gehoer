package voice

import (
	"slices"
	"strings"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/praise"
)

// No language is served another's recording, nor finds one in its place.
func TestEachLanguageItsOwnFiles(t *testing.T) {
	t.Chdir("../..") // the recordings lie at the project's root
	names := map[string]string{"nynorsk": "", "bokmål": "bm-",
		"english": "en-", "français": "fr-"}
	for _, l := range localization.Languages {
		for _, n := range []string{"bra.mp3", "bm-bra.mp3",
			"en-good.mp3", "fr-bien.mp3"} {
			begins := n[:3]
			if begins == "bra" {
				begins = ""
			}
			want := begins == names[l.Name] ||
				l == localization.Bokmal && begins == ""
			if serves(n, l) != want {
				t.Errorf("%s: %s served is %v, want %v",
					l.Name, n, !want, want)
			}
		}
	}
	// recorded in nynorsk, under these names, and in no other
	for _, l := range []*localization.Language{localization.English,
		localization.French} {
		for _, key := range []string{"Bra!", "stor ters", "rein kvint"} {
			if voicePath(localization.Nynorsk, key, 0) == "" {
				t.Errorf("%s has no recording at all", key)
			}
			if p := voicePath(l, key, 0); p != "" {
				t.Errorf("%s would say %s", l.Name, p)
			}
		}
	}
}

// What is unpacked ahead is all a language plays, and in bokmål nothing it
// has its own of.
func TestUnpackedIsWhatIsPlayed(t *testing.T) {
	names := []string{"bra.mp3", "stor-ters.mp3", "bm-bra.mp3",
		"en-good.mp3", "fr-bien.mp3"}
	for l, want := range map[*localization.Language][]string{
		localization.Nynorsk: {"bra.mp3", "stor-ters.mp3"},
		localization.Bokmal:  {"stor-ters.mp3", "bm-bra.mp3"},
		localization.English: {"en-good.mp3"},
		localization.French:  {"fr-bien.mp3"},
	} {
		if got := ahead(names, l); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", l.Name, got, want)
		}
	}
}

// The word that falls last agrees with the noun before it, and the tones'
// names are written out for the speech engine.
func TestSaidInFrench(t *testing.T) {
	fr := localization.French
	for text, want := range map[string]string{
		"fall2 mineure": "C'était une tierce | mineure.",
		"fall2 juste":   "C'était une quinte | juste.",
		"fall2 triton":  "C'était un | triton.",
		"do#":           "Do dièse.",
		"mib":           "Mi bémol.",
		"moll7":         "Mineur sept.",
		"komma Nivå 17": "Niveau 17, <| quinte juste.",
		"stor ters":     "Tierce majeure.",
	} {
		way := SpokenOf(text, nil)[0]
		if got := spelt(fr, said(fr, text, way)); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

// Every way of every line has French, also as it leads into a name: which
// of them is said is left to chance, so playing the game may miss one.
func TestEveryWayHasFrench(t *testing.T) {
	drill.BuildShapes()
	fr := localization.French
	localization.OnMissedFrench(func(s string) {
		t.Errorf("no French: %q", s)
	})
	defer localization.OnMissedFrench(nil)
	for _, text := range Texts(fr, praise.RankNames, nil) {
		if strings.HasPrefix(text, "rim ") {
			continue // Norwegian only
		}
		for _, way := range SpokenOf(text, praise.RankNames) {
			said(fr, text, way)
			shown(fr, text, way)
		}
	}
}
