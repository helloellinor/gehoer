package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gehoer/internal/control"
	"gehoer/internal/localization"
)

// A letter outside localization.Letters shows as an empty box or a «?»: no
// text in the word list or in the game's own code may have one.
func TestEveryLetterIsInTheFonts(t *testing.T) {
	// drawn as a shape (control.Back)
	have := append([]rune(control.Back), localization.Letters...)
	for _, r := range localization.UsedLetters() {
		if !slices.Contains(have, r) {
			t.Errorf("the word list has %q", r)
		}
	}
	files := token.NewFileSet()
	texts := 0
	look := func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING && lit.Kind != token.CHAR {
			return true
		}
		s := lit.Value
		if u, err := strconv.Unquote(s); err == nil {
			s = u
		}
		texts++
		for _, r := range s {
			// Leland's own signs are left whole, and are in
			// Unicode's private area
			private := r >= 0xE000 && r <= 0xF8FF
			if r >= 32 && !private && !slices.Contains(have, r) {
				t.Errorf("%s: %q", files.Position(lit.Pos()), r)
			}
		}
		return true
	}
	err := filepath.WalkDir("../../internal",
		func(path string, d fs.DirEntry, err error) error {
			if err != nil || !strings.HasSuffix(path, ".go") ||
				strings.HasSuffix(path, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(files, path, nil, 0)
			if err == nil {
				ast.Inspect(f, look)
			}
			return err
		})
	if err != nil {
		t.Fatal(err)
	}
	if texts < 1000 {
		t.Fatalf("only %d texts read", texts)
	}
}

// The cut fonts have every letter the whole ones have of those loaded.
func TestCutFontsKeepAllTheirLetters(t *testing.T) {
	for name, letters := range lettersOf {
		b, err := os.ReadFile("../../assets/fonts/hus/" + name)
		if os.IsNotExist(err) {
			t.Logf("%s is licensed, and not here", name)
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		whole, err := readTTF(b)
		if err != nil {
			t.Fatal(err)
		}
		cutBytes, err := cutFont(b, letters)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		cut, err := readTTF(cutBytes)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range letters {
			if whole.number(r) != cut.number(r) {
				t.Errorf("%s has lost %q", name, r)
			}
		}
	}
}
