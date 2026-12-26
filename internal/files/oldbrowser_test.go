package files

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// An answer log as two old versions left it in a browser. The logs are
// those of internal/game/testdata/oldsave (oldversions_test.go there tells
// of them), and parts.txt has how long each entry was that the old version
// divided them into: a player goes from the friends' page to the test page
// with the same storage.
//
// It is read whole, and it goes on: with one part at a time packed too.
func TestLogOfOldVersions(t *testing.T) {
	const saves = "../game/testdata/oldsave"
	for _, version := range []string{"963923e", "2cc50c7"} {
		dir := filepath.Join(saves, version+"-phone")
		log, err := os.ReadFile(filepath.Join(dir, "svar.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		lengths, err := os.ReadFile(filepath.Join(dir, "parts.txt"))
		if err != nil {
			t.Fatal(err)
		}
		want := strings.Split(strings.TrimSpace(string(log)), "\n")
		for _, packs := range []bool{false, true} {
			s := &mapStore{m: oldEntries(t, string(log),
				string(lengths))}
			p := &parts{store: s,
				packs: func() bool { return packs }}
			if len(s.m) < 2 {
				t.Fatalf("%s: %d entries, want two or more",
					version, len(s.m))
			}
			if !slices.Equal(opened(t, p, "svar"), want) {
				t.Errorf("%s: it reads wrong", version)
			}
			all := slices.Clone(want)
			for _, line := range answers(3) {
				p.add("svar", line+"\n")
				all = append(all, line)
			}
			if !slices.Equal(opened(t, p, "svar"), all) {
				t.Errorf("%s, packing %v: it goes on wrong",
					version, packs)
			}
			if got := IsPacked(s.m["svar#1"]); got != packs {
				t.Errorf("%s: the first part is packed: %v",
					version, got)
			}
		}
	}
}

// oldEntries divides a log into the entries a browser had: lengths has a
// line for each, its name and how many characters it was.
func oldEntries(t *testing.T, log, lengths string) map[string]string {
	t.Helper()
	entries := map[string]string{}
	for line := range strings.Lines(lengths) {
		var name string
		var n int
		if _, err := fmt.Sscan(line, &name, &n); err != nil {
			t.Fatal(err)
		}
		entries[name], log = log[:n], log[n:]
	}
	if log != "" {
		t.Fatalf("%d characters are in no entry", len(log))
	}
	return entries
}
