package game

import (
	"os"
	"path/filepath"
	"testing"
)

// submoduleFiles are the files New reads from the git submodules
// (.gitmodules), from the project's root: the SMuFL metadata and the
// Leland font. Without them New panics.
var submoduleFiles = []string{
	"external/smufl/metadata/glyphnames.json",
	"external/smufl/metadata/ranges.json",
	"external/smufl/metadata/classes.json",
	"assets/fonts/Leland/leland_metadata.json",
	"assets/fonts/Leland/Leland.otf",
}

// missingSubmodule names the first of submoduleFiles not under root,
// or "" when all are there.
func missingSubmodule(root string) string {
	for _, f := range submoduleFiles {
		if _, err := os.Stat(filepath.Join(root, f)); err != nil {
			return f
		}
	}
	return ""
}

// windowSkip is why TestMain did not run the checks that need a
// window, or "" when it ran them and they passed.
var windowSkip string

// TestWindowChecks shows what became of the checks TestMain runs on
// the main thread: passed, or skipped and why.
func TestWindowChecks(t *testing.T) {
	if windowSkip != "" {
		t.Skip(windowSkip)
	}
}
