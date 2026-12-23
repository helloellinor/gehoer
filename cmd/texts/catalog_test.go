package main

import (
	"go/constant"
	"go/token"
	"go/types"
	"strings"
	"testing"
	"unicode/utf8"
)

// A text folded over several lines is the same text to the compiler, and
// each line has room for what stands round it.
func TestFolded(t *testing.T) {
	long := "Frå kvint og oktav til alle tolv intervalla, oppover, " +
		"nedover og i samklang."
	for _, c := range []struct {
		text  string
		lines int
	}{
		{"", 1},
		{"Bra!", 1},
		{"komma ", 1},
		{long, 2},
		{long + " " + long, 3},
		{long + "  To mellomrom,  og eitt til slutt ", 2},
		{"«Sitat», \"hermeteikn\", ei ny line\nog %d av %s: " +
			long, 2},
		// a word is never cut, however long
		{strings.Repeat("å", 100), 1},
	} {
		code := folded(c.text)
		v, err := types.Eval(token.NewFileSet(), nil, token.NoPos, code)
		if err != nil {
			t.Errorf("%q: %v", c.text, err)
			continue
		}
		if got := constant.StringVal(v.Value); got != c.text {
			t.Errorf("%q became %q", c.text, got)
		}
		lines := strings.Split(code, "\n")
		if len(lines) != c.lines {
			t.Errorf("%q: %d lines, want %d:\n%s", c.text,
				len(lines), c.lines, code)
		}
		if len(lines) == 1 {
			continue
		}
		for _, l := range lines {
			l = strings.TrimSuffix(strings.TrimSpace(l), " +")
			if utf8.RuneCountInString(l) > textRoom {
				t.Errorf("%q: too long: %s", c.text, l)
			}
		}
	}
}
