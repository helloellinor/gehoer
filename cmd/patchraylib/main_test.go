package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every change finds its place, exactly once, in the raylib-go of go.mod,
// and what it says is then there. No C is compiled here: CI's Android job
// does that.
func TestPatchedCopy(t *testing.T) {
	from, err := moduleDir()
	if err != nil {
		t.Fatal(err)
	}
	to := filepath.Join(t.TempDir(), "raylib")
	if err := patchedCopy(from, to); err != nil {
		t.Fatal(err)
	}
	for _, c := range changes {
		data, err := os.ReadFile(filepath.Join(to, c.file))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), c.to) {
			t.Errorf("%s: not changed: %s", c.file, c.why)
		}
		if c.why == "" || !strings.Contains(c.to, "gehoer") {
			t.Errorf("%s: a change with no reason, or not "+
				"marked as ours: %q", c.file, c.to)
		}
	}
}

// With another raylib-go, where the place is gone or there twice, the
// build stops.
func TestPlaceMustBeThereOnce(t *testing.T) {
	c := change{file: "a.c", from: "here", to: "there", why: "a test"}
	for text, ok := range map[string]bool{
		"put it here": true, "gone": false, "here, here": false,
	} {
		dir := t.TempDir()
		path := filepath.Join(dir, c.file)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := c.make(dir); (err == nil) != ok {
			t.Errorf("%q: %v", text, err)
		}
	}
}
