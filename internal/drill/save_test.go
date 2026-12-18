package drill

import (
	"encoding/json"
	"strings"
	"testing"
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
