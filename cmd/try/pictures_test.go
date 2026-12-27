package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Only what has a say in the baked pictures is told of: not a file that
// has bake for PixelTexture alone, nor the rest of the file that loads the
// digits' font.
func TestDrawersChanged(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, name := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+name+"_NAME", "test")
		t.Setenv("GIT_"+name+"_EMAIL", "test@example.org")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	do := func(args ...string) string {
		t.Helper()
		out, err := git(args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	do("init", "-q")
	const (
		splash  = "internal/splash/splash.go"
		struck  = "internal/effects/struckdigits.go"
		fonts   = "internal/kit/fonts.go"
		letters = "internal/localization/letters.go"
		button  = "internal/material/button.go"
		game    = "internal/game/game.go"
	)
	first := map[string]string{
		splash: "package splash\nvar t = bake.PixelTexture(1, 1, p)\n",
		struck: "package effects\nvar a = bake.Later(n, w, h, f)\n",
		fonts: "package kit\nconst (\n\tdigitFontPath = \"a\"\n)\n" +
			"func loadFont() { load(128) }\n" +
			"func Digits() { bake.PixelTexture() }\n",
		letters: "package localization\nvar Letters = \"abc\"\n" +
			"const Other = 1\n",
		button: "package material\n",
		game:   "package game\nfunc f() { bake.Later() }\n",
	}
	commit := func(files map[string]string) string {
		t.Helper()
		for name, text := range files {
			err := os.MkdirAll(filepath.Dir(name), 0o755)
			if err == nil {
				err = os.WriteFile(name, []byte(text), 0o644)
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		do("add", "-A")
		do("commit", "-q", "--allow-empty", "-m", "x")
		return do("rev-parse", "HEAD")
	}
	release := commit(first)
	for _, c := range []struct {
		file, old, now string
		told           bool
	}{
		{splash, "(1, 1, p)", "(2, 2, p)", false},
		{game, "f()", "g()", false},
		{fonts, "Digits() {", "Digits() { more();", false},
		{fonts, "func loadFont", "// more\nfunc loadFont", false},
		{letters, "Other = 1", "Other = 2", false},
		{struck, "(n, w", "(m, w", true},
		// one that asks no more has a say in what was baked too
		{struck, "bake.Later(n, w, h, f)", "1", true},
		{button, "package material\n", "package material\n\n//\n", true},
		{fonts, "128", "160", true},
		{fonts, `"a"`, `"b"`, true},
		{letters, "abc", "abcd", true},
	} {
		text := strings.Replace(first[c.file], c.old, c.now, 1)
		if text == first[c.file] {
			t.Fatalf("%q is not in %s", c.old, c.file)
		}
		now := commit(map[string]string{c.file: text})
		got, err := drawersChanged(release, now)
		if err != nil {
			t.Fatal(err)
		}
		if told := slices.ContainsFunc(got, func(s string) bool {
			return strings.HasPrefix(s, c.file)
		}); told != c.told || len(got) > 1 {
			t.Errorf("%s, %q to %q: told of %q", c.file, c.old,
				c.now, got)
		}
		commit(first)
	}
}
