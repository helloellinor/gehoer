// texts keeps every text the player can meet in one file to rewrite,
// localization.txt (file.go), and writes the game's catalog and the
// web pages' lists from it (apply.go).
//
// The game's texts are string literals in the packages under internal/,
// every one of them, so a new package needs no line here; what is left
// out is named in codeFiles. A literal
// counts as a text when it reads as words: it has a space, or a
// Norwegian letter, or is called out («Medalje!»). Paths, keys, formats
// and shader code are left out.
//
// Run from the project folder, after rewriting a text or adding one
// to the code: go run ./cmd/texts -apply
//
// A text the code no longer has is kept at the end of the file, so what
// was written of it can be moved to the text that took its place. Then:
// go run ./cmd/texts -prune, which takes such texts out.
//
// go run ./cmd/texts -check writes nothing, and fails when -apply
// would change a file, -prune would take a text out, or a text has no
// French (CI runs it).
package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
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
	// one word called out: «Medalje!», «Omkamp?», or praise that leads into
	// a name: «Nettopp,»
	return unicode.IsUpper([]rune(s)[0]) &&
		strings.ContainsAny(s[len(s)-1:], "!?,")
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

// codeFiles lists the Go files under root that may hold texts, by file
// name, so a file moved from one package to another keeps its place in
// the catalog. It takes every package it finds: a list of packages kept
// by hand would lose a new one's texts without a word.
func codeFiles(root string) ([]string, error) {
	var files []string
	// WalkDir calls the function for every file and folder under root
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry,
		err error) error {
		if err != nil {
			return err
		}
		base := filepath.Base(path)
		if d.IsDir() {
			// the word lists and the catalog itself
			if base == "localization" {
				return filepath.SkipDir
			}
			return nil
		}
		switch {
		case filepath.Ext(base) != ".go",
			strings.HasSuffix(base, "_test.go"),
			// what only the speech engine is given
			base == "spokenfrench.go",
			// shader sources
			strings.Contains(base, "shader"),
			// the layout tool, which only a developer sees
			base == "layouttool.go", base == "panel.go",
			base == "dials.go",
			// the head of a sound file: "WAVEfmt "
			base == "tones.go":
			return nil
		}
		files = append(files, path)
		return nil
	})
	sort.Slice(files, func(i, j int) bool {
		a, b := filepath.Base(files[i]), filepath.Base(files[j])
		if a != b {
			return a < b
		}
		return files[i] < files[j]
	})
	return files, err
}

// gameTexts reads every text out of the game's code, in the order of
// its files and lines.
func gameTexts() []text {
	fset := token.NewFileSet()
	files, err := codeFiles("internal")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var all []text
	seen := map[string]bool{}
	for _, f := range files {
		base := filepath.Base(f)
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
// a panic, the os, log and errors packages, fmt.Errorf, raylib's log.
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
		p.Name == "errors" || sel.Sel.Name == "TraceLog" ||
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

// pruning is set by -prune: the texts the code no longer has are taken
// out of localization.txt instead of kept at its end. leftover is their
// keys, whether they are taken out or not.
var (
	pruning  bool
	leftover []string
)

// untold are the texts that have no French yet. The other languages are
// turned word by word where nobody has written them; French cannot be, so
// the player would meet nynorsk.
var untold []string

var errUsage = errors.New(
	"usage: go run ./cmd/texts -apply | -check | -prune")

// setMode sets what the run is to do, from the program's arguments: one
// switch, spelt right, since two of the three write files.
func setMode(args []string) error {
	if len(args) != 1 {
		return errUsage
	}
	switch args[0] {
	case "-apply": // what apply does unless told otherwise
	case "-check":
		checking = true
	case "-prune":
		pruning = true
	default:
		return errUsage
	}
	return nil
}

func main() {
	if err := setMode(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := apply(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if pruning {
		for _, s := range leftover {
			fmt.Fprintln(os.Stderr, "  removed:", s)
		}
	}
	// scripts/publish-test.sh knows the two faults by «out of step» and
	// «left over», and tells of the first one first: -prune before
	// -apply would lose the bokmål and English of a text only reworded
	if checking && len(leftover) > 0 {
		fmt.Fprintln(os.Stderr, "texts left over, not in the code;")
		fmt.Fprintln(os.Stderr, "run: go run ./cmd/texts -prune")
		for _, s := range leftover {
			fmt.Fprintln(os.Stderr, "  not used:", s)
		}
		if len(stale) == 0 {
			os.Exit(1)
		}
	}
	if len(stale) > 0 {
		fmt.Fprintln(os.Stderr, "texts out of step with the code;")
		fmt.Fprintln(os.Stderr, "run: go run ./cmd/texts -apply")
		for _, p := range stale {
			fmt.Fprintln(os.Stderr, "  would change:", p)
		}
		os.Exit(1)
	}
	if len(untold) > 0 {
		fmt.Fprintln(os.Stderr, "texts without French; write them on")
		fmt.Fprintln(os.Stderr, "their fr line in localization.txt:")
		for _, s := range untold {
			fmt.Fprintln(os.Stderr, "  no French:", s)
		}
		if checking {
			os.Exit(1)
		}
	}
}
