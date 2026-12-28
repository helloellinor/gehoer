//go:build !tinyweb

package main

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// gameSet is a small game: the music font and three files more.
func gameSet() fstest.MapFS {
	set := fstest.MapFS{
		"assets/a.txt":       {Data: []byte("a")},
		"assets/tones/c.mp3": {Data: []byte("cc")},
		"assets/z.txt":       {Data: []byte("zzz")},
	}
	for _, p := range musicFont {
		set[p] = &fstest.MapFile{Data: []byte("font")}
	}
	return set
}

func filesOf(t *testing.T, from fs.FS, to string) *gameFiles {
	t.Helper()
	g, err := newGameFiles(from, to)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// put writes a file in home, as another build or a fault may have left it.
func put(t *testing.T, home, path, data string) {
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

// start does what a start does, and gives the names written.
func start(t *testing.T, from fs.FS, home string) []string {
	t.Helper()
	g := filesOf(t, from, home)
	names := g.toWrite()
	if len(names) == 0 {
		return nil
	}
	if _, err := g.write(names); err != nil {
		t.Fatal(err)
	}
	if err := g.whole(); err != nil {
		t.Fatal(err)
	}
	return names
}

func checkSet(t *testing.T, set fstest.MapFS, home string) {
	t.Helper()
	for path, f := range set {
		data, err := os.ReadFile(filepath.Join(home, path))
		if err != nil || string(data) != string(f.Data) {
			t.Errorf("%s holds %q, %v", path, data, err)
		}
	}
}

// The files are written once, and again only as far as they must be; and
// every start ends with a whole set, and with the player's own untouched.
func TestGameFiles(t *testing.T) {
	set, home := gameSet(), t.TempDir()
	const own = "gehoer/framgang.json"
	put(t, home, own, "the player's")
	// from before there was a mark
	put(t, home, "assets/a.txt", "an older and longer one")
	all := len(set)
	remove := func(path string) {
		if err := os.RemoveAll(filepath.Join(home, path)); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		what   string
		before func()
		writes int
	}{
		{"the first start", func() {}, all},
		{"the next", func() {}, 0},
		{"one is gone", func() { remove("assets/a.txt") }, 1},
		{"one is cut off", func() {
			put(t, home, "assets/z.txt", "z")
		}, 1},
		{"the font is damaged, and as large", func() {
			put(t, home, musicFont[0], "fxnt")
		}, all},
		{"the write was cut off", func() {
			remove(markPath)
			put(t, home, "assets/z.txt", "???")
		}, all},
		{"all is gone, as after a backup", func() {
			remove("assets")
		}, all},
		{"another build, one file other and as large", func() {
			set["assets/a.txt"].Data = []byte("b")
		}, all},
		{"and after it", func() {}, 0},
	} {
		c.before()
		if got := start(t, set, home); len(got) != c.writes {
			t.Errorf("%s: %d written, want %d: %q", c.what,
				len(got), c.writes, got)
		}
		checkSet(t, set, home)
		data, err := os.ReadFile(filepath.Join(home, own))
		if err != nil || string(data) != "the player's" {
			t.Errorf("%s: the player's own: %q, %v", c.what, data,
				err)
		}
	}
}

// The mark is away for as long as the files are being written: a start cut
// off there leaves none, whatever it had got to.
func TestMarkComesLast(t *testing.T) {
	set, home := gameSet(), t.TempDir()
	start(t, set, home)
	g := filesOf(t, set, home)
	if _, err := g.write(g.paths[:2]); err != nil {
		t.Fatal(err)
	}
	if n := len(g.toWrite()); n != len(set) {
		t.Errorf("%d to write after a cut, want all %d", n, len(set))
	}
}

// One that cannot be written is told of, the first of them; the rest are
// written all the same, and what is missing is counted.
func TestFilesBlocked(t *testing.T) {
	set, home := gameSet(), t.TempDir()
	put(t, home, "assets/fonts", "a file where a folder should be")
	put(t, home, "assets/tones", "")
	g := filesOf(t, set, home)
	_, err := g.write(g.toWrite())
	if err == nil || !strings.Contains(err.Error(), "fonts") {
		t.Errorf("the first error is %v, want one of fonts", err)
	}
	if g.readable() {
		t.Error("the music font is not there, and is readable")
	}
	if n := g.missing(); n != 4+4+2 {
		t.Errorf("%d bytes missing, want 10", n)
	}
	delete(set, "assets/tones/c.mp3")
	for _, p := range musicFont {
		delete(set, p)
	}
	checkSet(t, set, home)
}

// two sets with the same names and sizes, built in as the game's files are
var (
	//go:embed testdata/one
	oneBuild embed.FS
	//go:embed testdata/other
	otherBuild embed.FS
)

// The stamp is another when anything is. Go's own sums are used where the
// files are built in, and each has one: with a Go that keeps them
// otherwise this fails, and every start reads all the files (builtInSums).
func TestStamp(t *testing.T) {
	stamp := func(from fs.FS) string { return filesOf(t, from, "").stamp }
	under := func(from fs.FS, dir string) fs.FS {
		sub, err := fs.Sub(from, dir)
		if err != nil {
			t.Fatal(err)
		}
		return sub
	}
	one, other := under(oneBuild, "testdata/one"),
		under(otherBuild, "testdata/other")
	if stamp(one) == stamp(other) {
		t.Error("two builds, one stamp, by the files read")
	}
	a, b := builtInSums(oneBuild), builtInSums(otherBuild)
	sumA, sumB := a["testdata/one/a.txt"], b["testdata/other/a.txt"]
	if len(sumA) < 16 || len(sumB) < 16 || sumA == sumB {
		t.Errorf("Go's sums of two files: %x and %x", sumA, sumB)
	}
	set := gameSet()
	was := stamp(set)
	set["assets/new.txt"] = set["assets/a.txt"]
	delete(set, "assets/a.txt")
	if stamp(set) == was {
		t.Error("a file has another name, and the stamp is the same")
	}
}

// The files the game cannot start without are among its files.
func TestMusicFont(t *testing.T) {
	src, err := os.ReadFile("../../internal/game/game.go")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(musicFont, func(p string) bool {
		return strings.HasSuffix(p, ".otf")
	}) {
		t.Error("no font among them")
	}
	for _, p := range musicFont {
		if _, err := os.Stat("../../" + p); err != nil {
			t.Error(err)
		}
		if !strings.Contains(string(src), `"`+p+`"`) {
			t.Errorf("the game does not load %s", p)
		}
	}
}
