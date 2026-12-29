package localization

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

// Every text of the catalog has French, with the numbers and words the
// game puts into it still in place.
func TestCatalogInFrench(t *testing.T) {
	verbs := regexp.MustCompile(`%[ds%]`)
	for _, c := range catalog {
		if c.fr == "" {
			t.Errorf("%q has no French", c.key)
			continue
		}
		want := verbs.FindAllString(c.key, -1)
		if got := verbs.FindAllString(c.fr, -1); !slices.Equal(got,
			want) {
			t.Errorf("%q: %q in %q, want %q", c.key, got, c.fr, want)
		}
	}
}

// French is spaced as French is: a narrow space before ! ? : ; % and
// inside « », a curled apostrophe, and no Norwegian letter. The keys that
// begin with «heim.» and the like are names, not texts.
func TestFrenchSpacing(t *testing.T) {
	wrong := regexp.MustCompile(
		`[^\x{202f}!?.][!?;»]|[^\x{202f}]:( |$)|«[^\x{202f}]|'|` +
			` %([^ds]|$)|[æøåÆØÅ]`)
	check := func(key, fr string) {
		name := strings.Contains(key, ".") &&
			!strings.Contains(key, " ")
		if name || key == fr {
			return
		}
		if at := wrong.FindString(fr); at != "" {
			t.Errorf("%q: %q has %q", key, fr, at)
		}
	}
	for _, c := range catalog {
		check(c.key, c.fr)
	}
	for key, fr := range toFrench {
		check(key, fr)
	}
}

// A text may go through Tr twice on its way to the screen: French is left
// as it is, and no French word is taken for a nynorsk one.
func TestFrenchTwice(t *testing.T) {
	for _, c := range catalog {
		once := French.Tr(c.key)
		if twice := French.Tr(once); twice != once {
			t.Errorf("%q: %q, and then %q", c.key, once, twice)
		}
	}
	for key := range toFrench {
		for _, k := range []string{key, Capital(key)} {
			once := French.Tr(k)
			if twice := French.Tr(once); twice != once {
				t.Errorf("%q: %q, and then %q", k, once, twice)
			}
		}
	}
	for name, usual := range French.AllNoteNames() {
		if got := French.Tr(usual); got != usual {
			t.Errorf("the tone %q (%q) became %q", usual, name, got)
		}
	}
}

// What the game puts together of texts, numbers and names is French all
// through: one and many, he and she.
func TestFrenchPutTogether(t *testing.T) {
	var missed []string
	OnMissedFrench(func(s string) { missed = append(missed, s) })
	defer OnMissedFrench(nil)
	for nn, want := range map[string]string{
		"Nivå 7":                 "Niveau 7",
		"om 1 minutt":            "dans 1 minute",
		"om 12 minutt":           "dans 12 minutes",
		"om 1 time":              "dans 1 heure",
		"om 3 dagar":             "dans 3 jours",
		"5 kort er klare no":     "5 cartes sont prêtes",
		"Du treng 80 %.":         "Il te faut 80_%.",
		"87%":                    "87_%",
		"87%  · 12":              "87_%  · 12",
		"rekord 1200":            "record 1200",
		"berre 40 unna":          "plus que 40",
		"ingen":                  "aucune",
		"1 kryss":                "1 dièse",
		"3 kryss":                "3 dièses",
		"1 b":                    "1 bémol",
		"2 b":                    "2 bémols",
		"Meister 2":              "Maître 2",
		"Meister 2!":             "Maître 2_!",
		"vesle ters":             "tierce mineure",
		"Stor ters":              "Tierce majeure",
		"rein kvart":             "quarte juste",
		"tritonus":               "triton",
		"dur":                    "majeur",
		"forstørra":              "augmenté",
		"forstørra sekund":       "seconde augmentée",
		"forminska septim":       "septième diminuée",
		"stor ters + oktav":      "tierce majeure + octave",
		"stor ters + 2 oktav":    "tierce majeure + 2 octaves",
		"Rein kvint.":            "Quinte juste.",
		"Vekeprøve: Stor ters":   "Test de la semaine_: Tierce majeure",
		"Bra, <| rein kvint.":    "Bien, <| quinte juste.",
		"Neste kort om 1 time":   "",
		"Tempo 90":               "Tempo 90",
		"Versjon 2026.12.27-abc": "Version 2026.12.27-abc",
		"Neste kort er klart om 5 minutt.": "La prochaine carte sera " +
			"prête dans 5 minutes.",
		"Ingenting no. Neste kort om 2 dagar.": "Rien pour l’instant. " +
			"Prochaine carte dans 2 jours.",
		"Nytt intervall. Vesle sekst. Lytt godt.": "Nouvel " +
			"intervalle. Sixte mineure. Écoute bien.",
		"Gratulerer. No er du Spelemann. Det kler deg.": "Félicitat" +
			"ions. Nouveau rang_: Instrumentiste. Ça te va bien.",
		"4 dagar på rad. Ein runde i dag òg?": "4 jours d’affilée. " +
			"On remet ça aujourd’hui_?",
	} {
		if want == "" {
			continue
		}
		want = strings.ReplaceAll(want, "_", thin)
		if got := French.Tr(nn); got != want {
			t.Errorf("%q: %q, want %q", nn, got, want)
		}
	}
	if len(missed) > 0 {
		t.Errorf("no French for %q", missed)
	}
	// and one there is no French for is told of, and never half French
	missed = nil
	if got := French.Tr("Ein ny tekst"); got != "Ein ny tekst" ||
		len(missed) != 1 {
		t.Errorf("a text without French: %q, told of %q", got, missed)
	}
}

// The tones are do ré mi, with sharps and flats after them, and may be
// typed without accents or written out.
func TestFrenchNoteNames(t *testing.T) {
	for _, c := range []struct {
		step int
		sign string
		want []string
	}{
		{0, "", []string{"do"}},
		{0, "sharp", []string{"do#", "dodièse", "dodiese"}},
		{1, "", []string{"ré", "re"}},
		{1, "flat", []string{"réb", "reb", "rébémol", "rebemol"}},
		{6, "flat", []string{"sib", "sibémol", "sibemol"}},
		{3, "doublesharp", []string{"fa##", "fadoubledièse",
			"fadoublediese"}},
	} {
		got := French.NoteNames(c.step, c.sign)
		if !slices.Equal(got, c.want) {
			t.Errorf("%d %s: %q, want %q", c.step, c.sign, got, c.want)
		}
	}
	for _, typed := range []string{"r", "ré", "re", "reb", "so", "mi",
		"mib", "do#", "dod", "la"} {
		if !French.IsNamePrefix(typed) {
			t.Errorf("%q is not taken", typed)
		}
	}
	for _, typed := range []string{"c", "h", "b", "fiss", "ut"} {
		if French.IsNamePrefix(typed) {
			t.Errorf("%q is taken for a French name", typed)
		}
	}
}

// The keys, on the circle and in full.
func TestFrenchKeys(t *testing.T) {
	for _, c := range []struct {
		place int
		minor bool
		want  string
	}{
		{0, false, "Do majeur"}, {0, true, "La mineur"},
		{6, false, "Fa dièse majeur"}, {9, false, "Mi bémol majeur"},
		{9, true, "Do mineur"}, {6, true, "Mi bémol mineur"},
		{3, true, "Fa dièse mineur"}, {10, false, "Si bémol majeur"},
	} {
		if got := French.KeyName(c.place, c.minor); got != c.want {
			t.Errorf("place %d: %q, want %q", c.place, got, c.want)
		}
	}
	_, small := French.CircleNames()
	if small[3] != "Fa#\u202fm" || small[11] != "Ré\u202fm" {
		t.Errorf("the minor keys on the circle are %q", small)
	}
	// the others as before
	for l, want := range map[*Language]string{Nynorsk: "ess-moll",
		English: "Eb minor"} {
		if got := l.KeyName(6, true); got != want {
			t.Errorf("%s: %q, want %q", l.Name, got, want)
		}
	}
}

// Every letter of the French texts is one the fonts are loaded with.
func TestFrenchLetters(t *testing.T) {
	for _, r := range UsedLetters() {
		if !slices.Contains(Letters, r) && !unicode.IsControl(r) {
			t.Errorf("%q (%U) is not in Letters", r, r)
		}
	}
}
