//go:build !tinyweb

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A phone in English gives an English game to whoever opens it for the
// first time, and at every start after; whoever has used it in nynorsk
// keeps that.
func TestMayBeEnglish(t *testing.T) {
	opened := func(home string) { // what each start leaves (prepare)
		err := os.MkdirAll(filepath.Join(home, "assets"), 0o755)
		if err != nil {
			t.Fatal(err)
		}
	}
	first := t.TempDir()
	used := t.TempDir()
	opened(used)
	for start := 1; start <= 3; start++ {
		if !mayBeEnglish(first) {
			t.Errorf("start %d of a new app: not English", start)
		}
		if mayBeEnglish(used) {
			t.Errorf("start %d of an app used before: English",
				start)
		}
		opened(first)
	}
}
