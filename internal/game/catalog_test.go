package game

import "testing"

// A text in the catalog is shown whole, as the catalog has it; the
// word lists only see a text the catalog lacks.
func TestCatalog(t *testing.T) {
	const all = "All akkordane"
	nn, nb, en := readCatalog([]wholeText{
		{all, all, "Alle akkordene", "Every chord"},
		{key: "to  \n", en: "two  \n"},
		{key: "Kjapp deg!", nn: "Skund deg!"},
	})
	if nb[all] != "Alle akkordene" || en[all] != "Every chord" ||
		en["to  \n"] != "two  \n" {
		t.Fatalf("read wrong: %q %q", nb, en)
	}
	if len(nn) != 1 {
		t.Fatalf("nynorsk holds more than the rewritten: %q", nn)
	}
	wasN, was := languages[0].whole, languages[2].whole
	wasB, wasE := bokmal, english
	defer func() {
		languages[0].whole, languages[2].whole = wasN, was
		bokmal, english = wasB, wasE
	}()
	languages[0].whole, languages[2].whole = nn, en
	setLang("english")
	if got := tr(all); got != "Every chord" {
		t.Errorf("the catalog was not asked: %q", got)
	}
	setLang("nynorsk")
	if got := tr(all); got != all {
		t.Errorf("nynorsk was changed: %q", got)
	}
	// nynorsk rewritten in the catalog is shown in place of the code's
	if got := tr("Kjapp deg!"); got != "Skund deg!" {
		t.Errorf("rewritten nynorsk not shown: %q", got)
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
	_, nb, en := readCatalog(catalog)
	if len(en) < 250 || len(nb) != len(en) {
		t.Fatalf("%d bokmål and %d English texts", len(nb), len(en))
	}
}
