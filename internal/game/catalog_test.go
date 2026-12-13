package game

import "testing"

// A text in the catalog is shown whole, as the catalog has it; the
// word lists only see a text the catalog lacks.
func TestCatalog(t *testing.T) {
	nb, en := readCatalog([]wholeText{
		{"All akkordane", "Alle akkordene", "Every chord"},
		{nn: "to  \n", en: "two  \n"},
	})
	if nb["All akkordane"] != "Alle akkordene" ||
		en["All akkordane"] != "Every chord" || en["to  \n"] != "two  \n" {
		t.Fatalf("read wrong: %q %q", nb, en)
	}
	was := languages[2].whole
	wasB, wasE := bokmal, english
	defer func() {
		languages[2].whole = was
		bokmal, english = wasB, wasE
	}()
	languages[2].whole = en
	setLang("english")
	if got := tr("All akkordane"); got != "Every chord" {
		t.Errorf("the catalog was not asked: %q", got)
	}
	setLang("nynorsk")
	if got := tr("All akkordane"); got != "All akkordane" {
		t.Errorf("nynorsk was changed: %q", got)
	}
}

// The count of signs on the circle of fifths reads as English does:
// one sharp, three sharps, two flats.
func TestSignsInEnglish(t *testing.T) {
	wasB, wasE := bokmal, english
	defer func() { bokmal, english = wasB, wasE }()
	setLang("english")
	want := map[int]string{0: "none", 1: "1 sharp", 3: "3 sharps",
		-1: "1 flat", -2: "2 flats", -5: "5 flats"}
	for n, w := range want {
		if got := tr(signsLabel(n)); got != w {
			t.Errorf("%d signs: %q, want %q", n, got, w)
		}
	}
	whole := map[string]string{
		"Halvt steg":     "Half step",
		"Faste forteikn": "Key signatures",
		"Les utan lyd":   "Read in silence",
	}
	for nn, w := range whole {
		if got := tr(nn); got != w {
			t.Errorf("%q: %q, want %q", nn, got, w)
		}
	}
}

// Every text of the shipped catalog has both translations.
func TestCatalogWhole(t *testing.T) {
	nb, en := readCatalog(catalog)
	if len(en) < 250 || len(nb) != len(en) {
		t.Fatalf("%d bokmål and %d English texts", len(nb), len(en))
	}
}
