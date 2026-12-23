package files

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The log in SAVES as this version keeps it in a browser: added to line
// by line. parts.txt gets each entry's name and its length.
func TestLogInABrowser(t *testing.T) {
	saves := os.Getenv("SAVES")
	log, err := os.ReadFile(filepath.Join(saves, "svar.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	s := &mapStore{m: map[string]string{}}
	p := parts{store: s}
	for _, line := range strings.SplitAfter(string(log), "\n") {
		if line != "" && !p.add("svar", line) {
			t.Fatal("not stored")
		}
	}
	var out strings.Builder
	for i := 1; i <= len(s.m); i++ {
		key := partKey("svar", i)
		fmt.Fprintln(&out, key, len(s.m[key]))
	}
	err = os.WriteFile(filepath.Join(saves, "parts.txt"),
		[]byte(out.String()), 0o644)
	if err != nil {
		t.Fatal(err)
	}
}

// What this version reads of a browser's log that main has kept: SAVES
// has main's entries, one file each, and gets the log as read here.
func TestReadMainsEntries(t *testing.T) {
	saves := os.Getenv("SAVES")
	names, err := filepath.Glob(filepath.Join(saves, "entry *"))
	if err != nil || len(names) == 0 {
		t.Fatal("no entries", err)
	}
	s := &mapStore{m: map[string]string{}}
	for _, name := range names {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		key := strings.TrimPrefix(filepath.Base(name), "entry ")
		s.m[key] = string(data)
	}
	p := parts{store: s}
	if !p.add("svar", "") {
		t.Fatal("not stored")
	}
	log, _ := p.read("svar")
	err = os.WriteFile(filepath.Join(saves, "svar.jsonl"), []byte(log),
		0o644)
	if err != nil {
		t.Fatal(err)
	}
}
