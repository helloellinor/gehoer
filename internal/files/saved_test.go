//go:build !js && !tinyweb

package files

import (
	"os"
	"path/filepath"
	"testing"
)

// A file written whole reads back as written, again after it is written
// over, and no temporary file is left beside it.
func TestWriteSavedRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gehoer", "framgang.json")
	for _, want := range []string{`{"stars":1}`, `{"stars":2}`} {
		if err := WriteSaved(path, []byte(want)); err != nil {
			t.Fatal(err)
		}
		got, err := ReadSaved(path)
		if err != nil || string(got) != want {
			t.Fatalf("read %q, %v; want %q", got, err, want)
		}
	}
	names, _ := os.ReadDir(filepath.Dir(path))
	if len(names) != 1 {
		t.Fatalf("files beside it: %v", names)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o644 {
		t.Fatalf("mode %v, want 0644", fi.Mode().Perm())
	}
}

// A write that fails says so and leaves the old file as it was.
func TestWriteSavedFailureKeepsOldFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may write in a read-only folder")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "framgang.json")
	old := []byte(`{"stars":7}`)
	if err := WriteSaved(path, old); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)
	if err := WriteSaved(path, []byte(`{}`)); err == nil {
		t.Fatal("the write into a read-only folder did not fail")
	}
	got, err := ReadSaved(path)
	if err != nil || string(got) != string(old) {
		t.Fatalf("old file now %q, %v; want %q", got, err, old)
	}
}

// A file that is in the way of the new one (here a folder) fails the
// rename: the error is returned and the temporary file is gone.
func TestWriteSavedFailedRenameCleansUp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "kort.json")
	if err := os.MkdirAll(filepath.Join(path, "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteSaved(path, []byte(`{}`)); err == nil {
		t.Fatal("the rename over a folder did not fail")
	}
	names, _ := os.ReadDir(dir)
	if len(names) != 1 {
		t.Fatalf("files left: %v", names)
	}
}

// Lines added to a file follow each other.
func TestAppendSaved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gehoer", "svar.jsonl")
	for _, line := range []string{"a\n", "b\n"} {
		if err := AppendSaved(path, []byte(line)); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := ReadSaved(path); string(got) != "a\nb\n" {
		t.Fatalf("read %q", got)
	}
}
