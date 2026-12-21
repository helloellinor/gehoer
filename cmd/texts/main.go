// texts keeps every text the player can meet in one file to rewrite,
// localization.txt (file.go), and writes the game's catalog and the
// web pages' lists from it (apply.go).
//
// The game's texts are string literals in internal/game, internal/kit,
// internal/drill (the lessons' titles), internal/voice,
// internal/praise (the words of praise, the ranks' names),
// internal/rhythm (the rhythm screen) and internal/menus (the pages
// behind home). A literal
// counts as a text when it reads as words: it has a space, or a
// Norwegian letter. Paths, keys, formats and shader code are left out.
//
// Run from the project folder, after rewriting a text or adding one
// to the code: go run ./cmd/texts -apply
//
// go run ./cmd/texts -check writes nothing, and fails when -apply
// would change a file (the tests in CI run it).
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type text struct {
	file string
	line int
	s    string
}

// words tells whether s reads as words for a person, not as a name for
// the program.
func words(s string) bool {
	if len(s) < 2 || strings.ContainsAny(s, "\n\t{}<>=;\\") {
		return false
	}
	if strings.Contains(s, "/") && !strings.Contains(s, " ") {
		return false // a path
	}
	letters, lower := 0, 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
		}
		if unicode.IsLower(r) {
			lower++
		}
	}
	if letters < 2 || lower == 0 {
		return false
	}
	// a format with nothing but verbs and signs in it
	bare := s
	for _, v := range []string{"%s", "%d", "%v", "%x", "%q", "%.1f",
		"%.0f", "ms"} {
		bare = strings.ReplaceAll(bare, v, "")
	}
	if strings.IndexFunc(bare, unicode.IsLetter) < 0 {
		return false
	}
	if strings.ContainsAny(s, "æøåÆØÅ") || strings.Contains(s, " ") {
		return true
	}
	return false
}

// joined is the text of string literals added together, if e is only that.
func joined(e ast.Expr) (string, bool) {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(x.Value)
		return s, err == nil
	case *ast.BinaryExpr:
		if x.Op != token.ADD {
			return "", false
		}
		a, ok1 := joined(x.X)
		b, ok2 := joined(x.Y)
		return a + b, ok1 && ok2
	case *ast.ParenExpr:
		return joined(x.X)
	}
	return "", false
}

// gameTexts reads every text out of the game's code, in the order of
// its files and lines.
func gameTexts() []text {
	fset := token.NewFileSet()
	// the screens, what they draw with (the name on the home screen),
	// what is practised (the lessons' titles), and what the voice says
	files, _ := filepath.Glob("internal/game/*.go")
	kit, _ := filepath.Glob("internal/kit/*.go")
	drill, _ := filepath.Glob("internal/drill/*.go")
	voice, _ := filepath.Glob("internal/voice/*.go")
	// and the words of praise and the ranks' names
	praise, _ := filepath.Glob("internal/praise/*.go")
	// the rhythm screen, a package of its own
	rhythm, _ := filepath.Glob("internal/rhythm/*.go")
	// the pages behind home, a package of their own
	menus, _ := filepath.Glob("internal/menus/*.go")
	files = append(append(append(files, kit...), drill...), voice...)
	files = append(append(append(files, praise...), rhythm...), menus...)
	// by file name, so a file moved between them keeps its place
	sort.Slice(files, func(i, j int) bool {
		return filepath.Base(files[i]) < filepath.Base(files[j])
	})
	var all []text
	seen := map[string]bool{}
	for _, f := range files {
		base := filepath.Base(f)
		// tests, and shader sources and the layout tool, which only a
		// developer sees (the word lists and the catalog lie in
		// internal/localization)
		if strings.HasSuffix(base, "_test.go") ||
			strings.Contains(base, "shader") ||
			base == "layouttool.go" || base == "panel.go" ||
			base == "dials.go" {
			continue
		}
		a, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		// a text found, at pos
		add := func(pos token.Pos, s string) {
			seen[s] = true
			line := fset.Position(pos).Line
			all = append(all, text{base, line, s})
		}
		ast.Inspect(a, func(n ast.Node) bool {
			// not what is printed for a developer, nor an import
			switch x := n.(type) {
			case *ast.ImportSpec:
				return false
			case *ast.CallExpr:
				if forDeveloper(x) {
					return false
				}
			case *ast.BinaryExpr:
				// "a text " + "written over two lines" is one
				// text
				if s, ok := joined(x); ok {
					if words(s) && !seen[s] {
						add(x.Pos(), s)
					}
					return false
				}
			case *ast.BasicLit:
				if x.Kind != token.STRING {
					return true
				}
				s, err := strconv.Unquote(x.Value)
				if err != nil || !words(s) || seen[s] {
					return true
				}
				add(x.Pos(), s)
			}
			return true
		})
	}
	return all
}

// forDeveloper reports whether a call prints for a developer: println,
// a panic, the os, log and errors packages, fmt.Errorf.
func forDeveloper(x *ast.CallExpr) bool {
	if id, ok := x.Fun.(*ast.Ident); ok {
		return id.Name == "println" || id.Name == "print" ||
			id.Name == "panic"
	}
	sel, ok := x.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	p, ok := sel.X.(*ast.Ident)
	return ok && (p.Name == "os" || p.Name == "log" ||
		p.Name == "errors" ||
		p.Name == "fmt" && sel.Sel.Name == "Errorf")
}

// checking is set by -check: nothing is written, and save only notes
// the files that -apply would change.
var (
	checking bool
	stale    []string
)

// save writes a file, or under -check notes it when its content would
// change.
func save(path string, data []byte) error {
	if !checking {
		return os.WriteFile(path, data, 0o644)
	}
	old, err := os.ReadFile(path)
	if err != nil || string(old) != string(data) {
		stale = append(stale, path)
	}
	return nil
}

func main() {
	checking = len(os.Args) > 1 && os.Args[1] == "-check"
	if err := apply(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(stale) > 0 {
		fmt.Fprintln(os.Stderr, "texts out of step with the code;")
		fmt.Fprintln(os.Stderr, "run: go run ./cmd/texts -apply")
		for _, p := range stale {
			fmt.Fprintln(os.Stderr, "  would change:", p)
		}
		os.Exit(1)
	}
}
