package game

import (
	"os"
	"path/filepath"
	"testing"

	"gehoer/internal/drill"
)

// The first time a build starts it copies what is saved; the tools and
// the tests, which are no build, never do. A wish has a copy back.
func TestCopySaved(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := filepath.Dir(drill.LoadCards().LogPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "framgang.json")
	save := func(s string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	list := func(want int) []drill.SaveCopy {
		t.Helper()
		all, err := drill.CopiesIn(dir).List()
		if err != nil || len(all) != want {
			t.Fatalf("%d copies, %v; want %d", len(all), err, want)
		}
		return all
	}
	t.Cleanup(func() {
		platform, Version, Commit = Platform{}, "", ""
	})
	save(`{"xp": 5}`)
	copySaved()
	list(0)

	Version, Commit = "1.0.7", "abc"
	copySaved()
	id := list(1)[0].ID

	save(`{"xp": 0}`)
	platform.RestoreWish = func() string { return id + " 1" }
	copySaved()
	list(2) // and what was there first
	if got, _ := os.ReadFile(path); string(got) != `{"xp": 5}` {
		t.Errorf("framgang.json is %s", got)
	}
}

// The settings show the commit short, and the branch without whose it is.
func TestBuiltFrom(t *testing.T) {
	t.Cleanup(func() { Commit, Branch = "", "" })
	for _, c := range []struct{ commit, branch, want string }{
		{"", "", ""},
		{"09628a2ef3b2e6d2721447bd", "", "09628a2"},
		{"09628a2ef3b2e6d2721447bd+", "eg/six-balls",
			"09628a2+ six-balls"},
	} {
		Commit, Branch = c.commit, c.branch
		if got := builtFrom(); got != c.want {
			t.Errorf("%q, want %q", got, c.want)
		}
	}
}
