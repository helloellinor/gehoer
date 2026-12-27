package gehoer

// Who may import whom.
//
// The packages under internal/ stand in rows, like the floors of a house:
// each rests on those below it and knows nothing of those above. So the
// bottom can be read, tested and changed without the top, and no two
// packages can come to need each other.
//
// These tests read the import lines of every file, whatever build it
// belongs to: the browser's and Android's too, which go vet on one machine
// leaves out. Tests may import what they like, and are not read.
//
// docs/ARCHITECTURE.md tells what each package is for, in the same rows.

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// row is one floor: a package in it may import those in the rows before.
type row struct {
	name     string
	packages []string
}

// rows are the floors, the lowest first. A new package gets a place here
// and a line in docs/ARCHITECTURE.md.
var rows = []row{
	{"base", []string{"files", "threads", "funnel", "localization",
		"praise", "drill", "look", "sound"}},
	{"rules", []string{"gamut", "quiz", "run"}},
	{"drawing", []string{"bake", "stopwatch", "material", "control",
		"notation", "piano"}},
	{"shared", []string{"kit", "layout", "effects", "voice", "splash",
		"commons"}},
	{"screens", []string{"menus", "chips", "staff", "scoreboard",
		"rhythm", "ladder", "signature", "nextstep"}},
	{"program", []string{"game", "dev"}},
}

// sideways are the imports within a row. They are few, and each has its
// reason: a package that needs its neighbour cannot be read alone.
var sideways = map[string]map[string]string{
	"drill": {
		"files":        "progress and cards are saved",
		"localization": "the shapes have their names from it",
	},
	"sound": {
		"files":   "the recordings are files",
		"threads": "they are unpacked beside the game",
	},
	"quiz":     {"gamut": "a question is spelled as tones"},
	"material": {"bake": "its pictures are slow to work out"},
	"control":  {"material": "buttons and panels are made of it"},
	"piano":    {"stopwatch": "its parts of a frame are timed"},
	"effects":  {"kit": "what flashes is text"},
	"splash":   {"kit": "it ends as the game's name, in its fonts"},
	"commons": {
		"kit":    "every screen draws and sounds with it",
		"layout": "a page's header is laid out there",
		"voice":  "every screen may speak",
	},
	"chips":      {"menus": "the Mac's row has the measures of home's"},
	"scoreboard": {"menus": "Vekeprøve's answers are rows of a menu"},
	"dev":        {"game": "its tools draw with the game"},
}

// raylib is what draws, sounds and reads the keys.
const raylib = "github.com/gen2brain/raylib-go/raylib"

// withoutRaylib are the folders that must not import raylib, with what
// would be lost.
var withoutRaylib = map[string]string{
	"internal/files":        onServer,
	"internal/localization": onServer,
	"internal/drill":        onServer,
	"internal/gamut":        onServer,
	"internal/threads":      "it only starts work",
	"internal/funnel":       "it only sends marks to the page",
	"internal/praise":       noWindow,
	"internal/quiz":         noWindow,
	"internal/run":          noWindow,
	"cmd/server":            onServer,
	"cmd/analyse":           onServer,
}

const (
	onServer = "it is part of the programs on the server, " +
		"which has no screen"
	noWindow = "its rules are to be tried without a window"
)

// rowOf is the number of the row a package stands in, or -1.
func rowOf(pkg string) int {
	return slices.IndexFunc(rows, func(r row) bool {
		return slices.Contains(r.packages, pkg)
	})
}

// wrong tells why package from may not import package to, both under
// internal/, or gives "" when it may.
func wrong(from, to string) string {
	f, t := rowOf(from), rowOf(to)
	switch {
	case f < 0 || t < 0:
		return "" // TestEveryPackageHasARow tells of it
	case t < f:
		return ""
	case t > f:
		return fmt.Sprintf("%s is in the row %q, below %s in %q. "+
			"Imports go down only. Let %s take what it needs as a "+
			"value, a func or an interface that the package above "+
			"fills in, or move the shared part down",
			from, rows[f].name, to, rows[t].name, from)
	case sideways[from][to] != "":
		return ""
	}
	return fmt.Sprintf("%s and %s are both in the row %q. Move what they "+
		"share to a row below, or, if one must rest on the other, "+
		"write it with its reason in sideways (imports_test.go)",
		from, to, rows[f].name)
}

// imported is one import line.
type imported struct {
	folder string // of the file, as "internal/look"
	path   string // what it imports
	at     string // file and line
}

// importsUnder reads the import lines of every Go file under the folders,
// but for the tests'.
func importsUnder(t *testing.T, folders ...string) []imported {
	t.Helper()
	var all []imported
	set := token.NewFileSet()
	read := func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(file, ".go") ||
			strings.HasSuffix(file, "_test.go") {
			return nil
		}
		src, err := parser.ParseFile(set, file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, i := range src.Imports {
			p, err := strconv.Unquote(i.Path.Value)
			if err != nil {
				return err
			}
			all = append(all, imported{
				folder: filepath.ToSlash(filepath.Dir(file)),
				path:   p,
				at: fmt.Sprintf("%s:%d", filepath.ToSlash(file),
					set.Position(i.Pos()).Line)})
		}
		return nil
	}
	for _, f := range folders {
		if err := filepath.WalkDir(f, read); err != nil {
			t.Fatal(err)
		}
	}
	return all
}

// inside is the package's name when p is one under internal/, else "".
func inside(p string) string {
	if pkg, ok := strings.CutPrefix(p, "internal/"); ok {
		return pkg
	}
	return ""
}

// Imports go down, or sideways where that is written with its reason.
func TestImportsGoDown(t *testing.T) {
	used := map[[2]string]bool{}
	for _, i := range importsUnder(t, "internal") {
		from := inside(i.folder)
		to := inside(strings.TrimPrefix(i.path, "gehoer/"))
		if to == "" {
			continue // Go's own, or another project's
		}
		used[[2]string{from, to}] = true
		if why := wrong(from, to); why != "" {
			t.Errorf("%s imports %s.\n%s.", i.at, i.path, why)
		}
	}
	for from, reasons := range sideways {
		for to := range reasons {
			if used[[2]string{from, to}] {
				continue
			}
			t.Errorf("%s no longer imports %s: take it out of "+
				"sideways", from, to)
		}
	}
}

// What must run without a screen imports nothing that needs one.
func TestNoRaylibWhereNoneMayBe(t *testing.T) {
	for _, i := range importsUnder(t, "internal", "cmd") {
		why, wall := withoutRaylib[i.folder]
		if !wall {
			continue
		}
		if i.path == raylib {
			t.Errorf("%s imports raylib, and %s may not: %s.",
				i.at, i.folder, why)
		}
		// what it imports of ours must be behind the same wall, or
		// raylib comes in that way
		of := strings.TrimPrefix(i.path, "gehoer/")
		if _, ok := withoutRaylib[of]; inside(of) != "" && !ok {
			t.Errorf("%s imports %s, which may draw, and %s may "+
				"not: %s.", i.at, i.path, i.folder, why)
		}
	}
}

// Every package under internal/ stands in one row, and every name in the
// rows is a package.
func TestEveryPackageHasARow(t *testing.T) {
	found := map[string]bool{}
	files, err := filepath.Glob("internal/*/*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		found[path.Base(path.Dir(filepath.ToSlash(f)))] = true
	}
	for pkg := range found {
		if rowOf(pkg) < 0 {
			t.Errorf("internal/%s stands in no row. Give it one "+
				"in rows (imports_test.go), and a line in "+
				"docs/ARCHITECTURE.md", pkg)
		}
	}
	seen := map[string]string{}
	for _, r := range rows {
		for _, pkg := range r.packages {
			if !found[pkg] {
				t.Errorf("the row %q has %s, and there is no "+
					"internal/%s", r.name, pkg, pkg)
			}
			if other := seen[pkg]; other != "" {
				t.Errorf("%s stands in both %q and %q",
					pkg, other, r.name)
			}
			seen[pkg] = r.name
		}
	}
}

// named is a file or folder of ours as the documents name it, in `…`.
var named = regexp.MustCompile("`((?:internal|cmd|web|scripts|docs|" +
	"android|packaging|assets|\\.github)/[\\w./-]+)`")

// The map names every package, and what the documents name is there.
func TestDocumentsFollowTheCode(t *testing.T) {
	for _, doc := range []string{"README.md", "CONTRIBUTING.md",
		"docs/ARCHITECTURE.md", "docs/PROVING.md"} {
		read, err := os.ReadFile(doc)
		if err != nil {
			t.Fatal(err)
		}
		text := string(read)
		for _, m := range named.FindAllStringSubmatch(text, -1) {
			if m[1] == "assets/baked" {
				continue // made on each machine, not in git
			}
			if _, err := os.Stat(m[1]); err != nil {
				t.Errorf("%s names %s, which is not there",
					doc, m[1])
			}
		}
		if doc != "docs/ARCHITECTURE.md" {
			continue
		}
		for _, r := range rows {
			for _, pkg := range r.packages {
				line := "\n- `" + pkg + "`: "
				if !strings.Contains(text, line) {
					t.Errorf("%s has no line for %s",
						doc, pkg)
				}
			}
		}
	}
}

// The rule itself, tried on imports that are not in the code: were it to
// let everything through, the tests above would be green for nothing.
func TestWrongImportsAreSeen(t *testing.T) {
	for _, c := range []struct {
		from, to string
		ok       bool
	}{
		{"kit", "look", true},         // down
		{"control", "material", true}, // sideways, with a reason
		{"look", "kit", false},        // up
		{"menus", "game", false},      // up, to the top
		{"quiz", "control", false},    // the rules know no drawing
		{"material", "control", false},
		{"rhythm", "ladder", false}, // one exercise and another
		{"game", "dev", false},      // the game and its tools
	} {
		if why := wrong(c.from, c.to); (why == "") != c.ok {
			t.Errorf("%s importing %s: allowed is %v, want %v (%s)",
				c.from, c.to, why == "", c.ok, why)
		}
	}
}
