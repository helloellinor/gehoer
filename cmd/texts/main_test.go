package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// A package nobody has told this tool about is read all the same, and so
// is one inside another; what is left out is left out by name.
func TestCodeFilesFindsNewPackages(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{
		"game/draw.go",
		"brandnew/page.go",
		"brandnew/inner/answer.go",
		"brandnew/page_test.go",
		"brandnew/notes.txt",
		"look/dials.go",
		"material/candyshader.go",
		"localization/english.go",
	} {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files, err := codeFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range files {
		rel, err := filepath.Rel(root, f)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, filepath.ToSlash(rel))
	}
	// by file name, whatever package it is in
	want := []string{"brandnew/inner/answer.go", "game/draw.go",
		"brandnew/page.go"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
