//go:build !tinyweb

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// The game's files are written each at its own path, over older ones. One
// that cannot be written is told of, the first of them, and the rest are
// written all the same.
func TestWriteFiles(t *testing.T) {
	game := fstest.MapFS{
		"assets/a.txt":       {Data: []byte("a")},
		"assets/fonts/b.ttf": {Data: []byte("b")},
		"assets/tones/c.mp3": {Data: []byte("c")},
		"assets/z.txt":       {Data: []byte("z")},
	}
	check := func(home string, missing ...string) {
		t.Helper()
		gone := strings.Join(missing, " ")
		for path, f := range game {
			if strings.Contains(gone, path) {
				continue
			}
			data, err := os.ReadFile(filepath.Join(home, path))
			if err != nil || string(data) != string(f.Data) {
				t.Errorf("%s holds %q, %v", path, data, err)
			}
		}
	}
	put := func(home, path, data string) {
		t.Helper()
		target := filepath.Join(home, path)
		err := os.MkdirAll(filepath.Dir(target), 0o755)
		if err == nil {
			err = os.WriteFile(target, []byte(data), 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}

	updated := t.TempDir()
	put(updated, "assets/a.txt", "an older and longer one")
	if err := writeFiles(game, updated); err != nil {
		t.Error(err)
	}
	check(updated)

	// files where the folders should be: nothing can be written there
	blocked := t.TempDir()
	put(blocked, "assets/fonts", "")
	put(blocked, "assets/tones", "")
	err := writeFiles(game, blocked)
	if err == nil || !strings.Contains(err.Error(), "fonts") {
		t.Errorf("the first error is %v, want one of fonts", err)
	}
	check(blocked, "assets/fonts/b.ttf", "assets/tones/c.mp3")
}
