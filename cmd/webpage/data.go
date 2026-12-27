package main

// -data <folder>: the files the game reads as it starts, laid out for the
// browser build (build-wasm.sh): what is in assets/fonts and assets/piano,
// but for what only the web page or a reader of the repository uses. The
// letters the game never draws are cut out of its text fonts.

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gehoer/internal/localization"
)

// lettersOf are the letters kit.LoadFonts loads of each font that is cut.
var lettersOf = map[string][]rune{
	"Ubuntu-R.ttf":         localization.Letters,
	"Ubuntu-M.ttf":         localization.Letters,
	"UnionGothic-Vid.ttf":  localization.Letters,
	"UnionGothic-Logo.ttf": []rune(localization.NameLetters),
}

// textFonts must have every letter of the texts.
var textFonts = []string{"Ubuntu-R.ttf", "Ubuntu-M.ttf"}

// unread tells whether the game never reads a file. A new one is taken to
// be read, so none is ever left out by mistake.
func unread(name string) bool {
	if strings.HasPrefix(name, "LICENSE") {
		return false // goes where the font or the piano goes
	}
	switch filepath.Ext(name) {
	case ".woff2", ".txt", ".md":
		return true
	}
	return name[0] == '.' || name == "LelandText.otf"
}

// layData copies the game's files from assets into folder.
func layData(assets, folder string) error {
	for _, part := range []string{"fonts", "piano"} {
		root := filepath.Join(assets, part)
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry,
			err error) error {
			if err != nil || d.IsDir() || unread(d.Name()) {
				return err
			}
			inside, err := filepath.Rel(assets, path)
			if err != nil {
				return err
			}
			return layFile(path, filepath.Join(folder, inside))
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// layFile copies one file, cut if it is one of the text fonts.
func layFile(from, to string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	name := filepath.Base(from)
	if letters := lettersOf[name]; letters != nil {
		if b, err = cutFont(b, letters); err != nil {
			fail("%s: %v", from, err)
		}
	}
	if slices.Contains(textFonts, name) {
		if missing := lettersMissing(b); len(missing) > 0 {
			fail("%s has not all the letters of the texts: %q "+
				"(localization.Letters)", from, missing)
		}
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, b, 0o644)
}

// lettersMissing are the letters of the texts that a font has not. The
// narrow space of French is in none: the game makes it (kit.loadFont).
func lettersMissing(font []byte) []rune {
	f, err := readTTF(font)
	if err != nil {
		fail("%v", err)
	}
	return slices.DeleteFunc(localization.UsedLetters(),
		func(r rune) bool {
			return r == localization.ThinSpace || f.number(r) != 0
		})
}
