package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os/exec"
	"slices"
	"strings"
)

// What has a say in what the baked pictures look like (internal/bake), and
// so is looked at for changes since the release they are of:
//
//   - everything in the folders drawers
//   - the files that ask for a baked picture (asksForPicture). Many more
//     import bake only for PixelTexture, which reads no baked file. Those
//     of internal/game only have the pictures made in time
//   - the declarations digitFont. The score's digits are struck into metal
//     by the picture of their font (internal/effects/struckdigits.go), and
//     where each lies in it hangs on how the font is loaded
var drawers = []string{"internal/bake", "internal/look",
	"internal/material", "assets/fonts"}

const asksForPicture = `bake\.(Picture|Later|Texture)\(`

var digitFont = []struct {
	file  string
	names []string
}{
	{"internal/kit/fonts.go",
		[]string{"digitFontPath", "loadFont", "LoadFonts"}},
	{"internal/localization/letters.go", []string{"Letters"}},
}

// warnOfPictures says so when what draws the baked pictures has changed
// since the release's commit: the game would show the old ones, or work new
// ones out while it is played.
func warnOfPictures(release string) error {
	if release == "" {
		fmt.Println("WARNING: it is not known what commit the baked " +
			"pictures are from, so they may be old.")
		return nil
	}
	changed, err := drawersChanged(release, "HEAD")
	if err != nil || len(changed) == 0 {
		return err
	}
	fmt.Printf("WARNING: these have a say in the baked pictures, "+
		"and have changed since the release (%s):\n  %s\n"+
		"The pictures are the release's: some may look old, or "+
		"come late. scripts/bake-assets.sh makes new ones.\n",
		release[:7], strings.Join(changed, "\n  "))
	return nil
}

// drawersChanged names what has a say in the baked pictures and is not the
// same in the two commits.
func drawersChanged(from, to string) ([]string, error) {
	look := slices.Clone(drawers)
	for _, commit := range []string{from, to} {
		files, err := askers(commit)
		if err != nil {
			return nil, err
		}
		look = append(look, files...)
	}
	out, err := git(append([]string{"diff", "--name-only", from, to,
		"--"}, look...)...)
	if err != nil {
		return nil, err
	}
	var changed []string
	for f := range strings.Lines(out) {
		if f = strings.TrimSpace(f); !strings.HasSuffix(f, "_test.go") {
			changed = append(changed, f)
		}
	}
	for _, d := range digitFont {
		old, err := declared(from, d.file, d.names)
		if err != nil {
			return nil, err
		}
		now, err := declared(to, d.file, d.names)
		if err != nil {
			return nil, err
		}
		if old != now {
			changed = append(changed, d.file+
				" (how the digits' font is loaded)")
		}
	}
	return changed, nil
}

// askers are the files of a commit that ask for a baked picture.
func askers(commit string) (files []string, err error) {
	out, err := git("grep", "-lE", asksForPicture, commit, "--",
		"internal", ":!internal/game")
	if exit := new(exec.ExitError); errors.As(err, &exit) &&
		exit.ExitCode() == 1 {
		return nil, nil // git grep found none
	}
	for line := range strings.Lines(out) {
		files = append(files, strings.TrimSpace(
			strings.TrimPrefix(line, commit+":")))
	}
	return files, err
}

// declared is the code of the named declarations in a commit's file,
// without comments; "" when the file is not there.
func declared(commit, file string, names []string) (string, error) {
	listed, err := git("ls-tree", "--name-only", commit, "--", file)
	if err != nil || listed == "" {
		return "", err
	}
	src, err := git("show", commit+":"+file)
	if err != nil {
		return "", err
	}
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, file, src, parser.SkipObjectResolution)
	if err != nil {
		return "", err
	}
	var code bytes.Buffer
	add := func(name string, node ast.Node) {
		if slices.Contains(names, name) && err == nil {
			err = printer.Fprint(&code, set, node)
			code.WriteString("\n")
		}
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			d.Doc = nil
			add(d.Name.Name, d)
		case *ast.GenDecl:
			for _, s := range d.Specs {
				if v, ok := s.(*ast.ValueSpec); ok {
					v.Doc, v.Comment = nil, nil
					add(v.Names[0].Name, v)
				}
			}
		}
	}
	return code.String(), err
}
