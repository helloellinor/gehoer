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

// Every text of the shipped catalog has both translations.
func TestCatalogWhole(t *testing.T) {
	nb, en := readCatalog(catalog)
	if len(en) < 250 || len(nb) != len(en) {
		t.Fatalf("%d bokmål and %d English texts", len(nb), len(en))
	}
}
