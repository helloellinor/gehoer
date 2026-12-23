package files

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// A folder that is not there has no names, and that is no fault: a fresh
// clone has no baked pictures. One that is there and cannot be read has
// none to give either, but says so in the log. Both hold from disk and
// from the files built in.
func TestNames(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"full", "empty"} {
		if err := os.Mkdir(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(dir, "full", "a.png")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { Embedded = nil })
	for _, c := range []struct {
		folder string
		names  int
		logged bool
	}{
		{"full", 1, false},
		{"empty", 0, false},
		{"missing", 0, false},
		// a file where a folder was looked for cannot be listed
		{"full/a.png", 0, true},
	} {
		Embedded = nil
		checkNames(t, "disk", filepath.Join(dir, c.folder),
			c.names, c.logged)
		if c.folder == "empty" {
			continue // a MapFS has no folder without files
		}
		Embedded = fstest.MapFS{"full/a.png": {}}
		checkNames(t, "built in", c.folder, c.names, c.logged)
	}
}

// checkNames lists a folder, and compares how many names it gave, and
// whether it wrote in the log, with what is wanted.
func checkNames(t *testing.T, from, dir string, names int, logged bool) {
	t.Helper()
	var said bytes.Buffer
	log.SetOutput(&said)
	defer log.SetOutput(os.Stderr)
	got := Names(dir)
	if len(got) != names {
		t.Errorf("%s, %s: names %q, want %d", from, dir, got, names)
	}
	if (said.Len() > 0) != logged {
		t.Errorf("%s, %s: logged %q, want a line: %v",
			from, dir, said.String(), logged)
	}
}
