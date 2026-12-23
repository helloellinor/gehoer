package files

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The log in SAVES, packed, as main reads it in a browser: put in its place
// as lines.
func TestOpenedInABrowser(t *testing.T) {
	name := filepath.Join(os.Getenv("SAVES"), "svar.jsonl")
	log, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	s := &mapStore{m: map[string]string{"svar": string(log)}}
	p := parts{store: s}
	r, ok := p.open("svar")
	if !ok {
		t.Fatal("not there")
	}
	lines, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, lines, 0o644); err != nil {
		t.Fatal(err)
	}
}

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
