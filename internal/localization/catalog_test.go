package localization

import "testing"

// A text in the catalog is shown whole, as the catalog has it; the
// word lists only see a text the catalog lacks.
func TestCatalog(t *testing.T) {
	const all = "All akkordane"
	nn, nb, en := readCatalog([]wholeText{
		{all, all, "Alle akkordene", "Every chord", "Tous"},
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
	wasN, was := Nynorsk.whole, English.whole
	defer func() { Nynorsk.whole, English.whole = wasN, was }()
	Nynorsk.whole, English.whole = nn, en
	if got := English.Tr(all); got != "Every chord" {
		t.Errorf("the catalog was not asked: %q", got)
	}
	if got := Nynorsk.Tr(all); got != all {
		t.Errorf("nynorsk was changed: %q", got)
	}
	// nynorsk rewritten in the catalog is shown in place of the code's
	if got := Nynorsk.Tr("Kjapp deg!"); got != "Skund deg!" {
		t.Errorf("rewritten nynorsk not shown: %q", got)
	}
}

// Whole texts of the shipped catalog come out in English.
func TestWholeInEnglish(t *testing.T) {
	whole := map[string]string{
		"Halvt steg":     "Half step",
		"Faste forteikn": "Key signatures",
		"Les utan lyd":   "Read in silence",
	}
	for nn, w := range whole {
		if got := English.Tr(nn); got != w {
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
