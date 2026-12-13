// texts lays every text the player can meet out in one file, to be read
// through: where it stands in the code, the text as written (nynorsk),
// and what the game makes of it in bokmål and in English.
//
// The texts are string literals in internal/game. A literal counts as
// a text when it reads as words: it has a space, or a Norwegian letter,
// or the game's word lists change it. Paths, keys, formats and shader
// code are left out. A translation that still has Norwegian letters in
// it, or is no different from the nynorsk, is marked «?»: the word
// lists did not reach it.
//
// Run from the project folder: go run ./cmd/texts > docs/TEXTS.md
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

	"gehoer/internal/game"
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
	for _, v := range []string{"%s", "%d", "%v", "%x", "%q", "%.1f", "%.0f", "ms"} {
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

func main() {
	dir := "internal/game"
	fset := token.NewFileSet()
	files, _ := filepath.Glob(dir + "/*.go")
	sort.Strings(files)
	var all []text
	seen := map[string]bool{}
	for _, f := range files {
		base := filepath.Base(f)
		// the word lists themselves, tests, and shader sources
		// and the layout tool, which only a developer sees
		if strings.HasSuffix(base, "_test.go") || base == "english.go" ||
			base == "lang.go" || strings.Contains(base, "shader") ||
			strings.HasPrefix(base, "catalog") ||
			base == "layouttool.go" || base == "panel.go" || base == "dials.go" {
			continue
		}
		a, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		ast.Inspect(a, func(n ast.Node) bool {
			// not what is printed for a developer, nor an import
			switch x := n.(type) {
			case *ast.ImportSpec:
				return false
			case *ast.CallExpr:
				if id, ok := x.Fun.(*ast.Ident); ok &&
					(id.Name == "println" || id.Name == "print" || id.Name == "panic") {
					return false
				}
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
					if p, ok := sel.X.(*ast.Ident); ok &&
						(p.Name == "os" || p.Name == "log" || p.Name == "errors" ||
							p.Name == "fmt" && sel.Sel.Name == "Errorf") {
						return false
					}
				}
			case *ast.BinaryExpr:
				// "a text " + "written over two lines" is one text
				if s, ok := joined(x); ok {
					if words(s) && !seen[s] {
						seen[s] = true
						all = append(all, text{base, fset.Position(x.Pos()).Line, s})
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
				seen[s] = true
				all = append(all, text{base, fset.Position(x.Pos()).Line, s})
			}
			return true
		})
	}
	src := make([]string, len(all))
	for i, t := range all {
		src[i] = t.s
	}
	nb, en := game.Translations(src)
	cell := func(s string) string {
		return strings.ReplaceAll(strings.ReplaceAll(s, "|", "\\|"), "\n", " ")
	}
	doubt := func(nn, tr string, english bool) string {
		if english && (strings.ContainsAny(tr, "æøåÆØÅ") || tr == nn) {
			return "? " + tr
		}
		return tr
	}
	if len(os.Args) > 1 && os.Args[1] == "-catalog" {
		printCatalog(all, nb, en)
		return
	}
	fmt.Println("# The game's texts")
	fmt.Println()
	fmt.Println("Made by `go run ./cmd/texts`; do not edit by hand. Every text the")
	fmt.Println("player can meet: as written in the code (nynorsk), and as the game")
	fmt.Println("turns it into bokmål and English. «?» marks an English text that")
	fmt.Println("still has Norwegian in it, or was not changed at all.")
	fmt.Println()
	doubts := 0
	last := ""
	for i, t := range all {
		if t.file != last {
			fmt.Printf("\n## %s\n\n", t.file)
			fmt.Println("| line | nynorsk | bokmål | English |")
			fmt.Println("|---:|---|---|---|")
			last = t.file
		}
		e := doubt(t.s, en[i], true)
		if strings.HasPrefix(e, "? ") {
			doubts++
		}
		fmt.Printf("| %d | %s | %s | %s |\n", t.line, cell(t.s), cell(nb[i]), cell(e))
	}
	webN, webMissing := printWeb(cell)
	fmt.Fprintf(os.Stderr, "%d texts, %d marked «?»\n",
		len(all)+webN, doubts+webMissing)
}
