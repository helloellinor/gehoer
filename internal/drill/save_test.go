package drill

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gehoer/internal/files"
	"gehoer/internal/localization"
)

// The cards' file holds the cards alone, as it did before the store
// moved here: a path is no part of a player's saved state.
func TestCardFileHoldsCardsAlone(t *testing.T) {
	c := CardStore{LogPath: "/somewhere/svar.jsonl"}
	b, err := json.Marshal(&c)
	if err != nil {
		t.Fatal(err)
	}
	if s := string(b); strings.Contains(s, "somewhere") ||
		strings.Contains(s, "LogPath") {
		t.Fatalf("the path went into the file: %s", s)
	}
}

// savedPath is where a saved file of the game lies under the test's
// HOME.
func savedPath(t *testing.T, name string) string {
	dir, err := files.SavedDir()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "gehoer", name)
}

// A progress file cut short does not parse. Loading it leaves it as it
// was, though its scale is old (which would save at once), and keeps a
// copy as .bak.
func TestTruncatedProgressIsKept(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := savedPath(t, "framgang.json")
	torn := []byte(`{"best": {"intervall/0": 90}, "stars": 4, "xp": 12`)
	if err := files.WriteSaved(path, torn); err != nil {
		t.Fatal(err)
	}
	LoadProgress()
	if got, _ := os.ReadFile(path); string(got) != string(torn) {
		t.Fatalf("framgang.json written over: %q", got)
	}
	if got, _ := os.ReadFile(path + ".bak"); string(got) != string(torn) {
		t.Fatalf("framgang.json.bak is %q", got)
	}
}

// A .bak already there is not written over by a later damaged file.
func TestExistingBackupIsKept(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := savedPath(t, "kort.json")
	first := []byte(`{"cards": {"a": `)
	if err := files.WriteSaved(path+".bak", first); err != nil {
		t.Fatal(err)
	}
	torn := []byte(`not json`)
	if err := files.WriteSaved(path, torn); err != nil {
		t.Fatal(err)
	}
	c := LoadCards()
	if c.Cards == nil {
		t.Fatal("no card map after a damaged file")
	}
	if got, _ := os.ReadFile(path + ".bak"); string(got) != string(first) {
		t.Fatalf("kort.json.bak written over: %q", got)
	}
	if got, _ := os.ReadFile(path); string(got) != string(torn) {
		t.Fatalf("kort.json written over: %q", got)
	}
}

// A cards file that parses round-trips, and no .bak is made for it.
func TestCardsRoundTrip(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	BuildShapes(localization.NewNynorskLocalization("C", "dur"))
	c := LoadCards()
	id := Card{Kind: KindInterval, Shape: R5}.ID()
	c.IntroduceID(id)
	if _, ok := LoadCards().Cards[id]; !ok {
		t.Fatalf("card %s lost on reload", id)
	}
	path := savedPath(t, "kort.json")
	if _, err := os.Stat(path + ".bak"); !os.IsNotExist(err) {
		t.Fatalf("a .bak for a file that parses: %v", err)
	}
}
