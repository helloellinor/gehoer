package scoreboard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The score and «Ny rekord!» stand at one size (2026-12-27): nothing on the
// boards swells.
func TestNothingSwells(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) < 2 {
		t.Fatal(files, err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(f, "_test.go") &&
			strings.Contains(string(b), "effects.Swell(") {
			t.Errorf("something swells in %s", f)
		}
	}
}
