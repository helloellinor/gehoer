package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The log in SAVES as main keeps it in a browser that packs: each entry
// in a file of its own, "entry svar#1" and on.
func TestPackedInABrowser(t *testing.T) {
	saves := os.Getenv("SAVES")
	log, err := os.ReadFile(filepath.Join(saves, "svar.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	s := &mapStore{m: map[string]string{}}
	p := parts{store: s, packs: func() bool { return true }}
	for _, line := range strings.SplitAfter(string(log), "\n") {
		if line != "" && !p.add("svar", line) {
			t.Fatal("not stored")
		}
	}
	for key, value := range s.m {
		packed := strings.Count(value, "\n") > 0 &&
			HasPacked(value)
		t.Logf("%s: %d characters, packed %v", key, len(value), packed)
		err := os.WriteFile(filepath.Join(saves, "entry "+key),
			[]byte(value), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
}
