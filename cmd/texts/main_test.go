package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Only -apply and -prune may write. A switch mistyped must stop the run,
// or a -check spelt wrong writes over the files it was to check.
func TestSetMode(t *testing.T) {
	defer func() { checking, pruning = false, false }()
	for _, c := range []struct {
		args         []string
		check, prune bool
		ok           bool
	}{
		{[]string{"-check"}, true, false, true},
		{[]string{"-prune"}, false, true, true},
		{[]string{"-apply"}, false, false, true},
		{[]string{"-chekc"}, false, false, false},
		{[]string{"-check", "-prune"}, false, false, false},
		{nil, false, false, false},
	} {
		checking, pruning = false, false
		err := setMode(c.args)
		if (err == nil) != c.ok {
			t.Errorf("%q: error %v", c.args, err)
		}
		if c.ok && (checking != c.check || pruning != c.prune) {
			t.Errorf("%q: checking %v, pruning %v", c.args,
				checking, pruning)
		}
	}
}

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
		"voice/spokenfrench.go",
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
