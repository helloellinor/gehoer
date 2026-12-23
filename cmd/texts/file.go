package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// localization.txt, at the top of the project, is where the texts are
// rewritten: the game's, and the two web pages'. Each text is four
// lines:
//
//	= Kjapp deg!
//	nn Kjapp deg!
//	nb Kjapp deg!
//	en Hurry up!
//
// The «=» line is the text as the code has it, and is how the text is
// found; it is left alone. The other three are what is shown, and are
// free to rewrite. A «##» line names the file the texts under it come
// from; any other «#» line is a note.
const localizationFile = "localization.txt"

const fileHead = `# Gehør's texts: the game's, and the two web pages'.
#
# Each text is four lines. The line with = is the text as the code has
# it: leave that one alone. Rewrite the other three freely:
#
#   nn  what is shown in nynorsk
#   nb  what is shown in bokmål
#   en  what is shown in English
#
# %d and %s stand for a number or a word the game puts in: keep them.
# A text in "quotes" begins or ends with a space, which the quotes keep.
# Lines that begin with # are notes, and ## names where the texts under
# it come from.
#
# To put what is rewritten here into the game and the pages, run
#   go run ./cmd/texts -apply
# from the project folder.
`

// entry is one text of the file.
type entry struct {
	section string // the file it comes from: «blitz.go», «web/index.html»
	key     string // as the code has it
	nn      string
	nb      string
	en      string
}

// plain tells whether s can stand in the file as it is: no space at
// either end to lose, no line break, and no quote to be mistaken.
func plain(s string) bool {
	return s != "" && s == strings.TrimSpace(s) &&
		!strings.ContainsAny(s, "\n\t\"\\")
}

// write gives s as it stands in the file.
func write(s string) string {
	if plain(s) {
		return s
	}
	return strconv.Quote(s)
}

// read gives the text a line of the file holds.
func read(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
	}
	return s
}

// readLocalization gives the texts of the file, in its order; none if
// there is no file yet.
func readLocalization(path string) ([]entry, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []entry
	section := ""
	var now *entry
	wrong := func(n int, what string) error {
		return fmt.Errorf("%s:%d: %s", path, n, what)
	}
	lines := bufio.NewScanner(f)
	lines.Buffer(make([]byte, 1<<20), 1<<20)
	for n := 1; lines.Scan(); n++ {
		line := strings.TrimSpace(lines.Text())
		mark, rest, _ := strings.Cut(line, " ")
		switch {
		case line == "":
			now = nil
		case mark == "##":
			section = strings.TrimSpace(rest)
		case strings.HasPrefix(mark, "#"):
		case mark == "=":
			k := read(rest)
			out = append(out, entry{section, k, k, k, k})
			now = &out[len(out)-1]
		case now == nil:
			return nil, wrong(n, "a text must begin with a = line")
		case mark == "nn":
			now.nn = read(rest)
		case mark == "nb":
			now.nb = read(rest)
		case mark == "en":
			now.en = read(rest)
		default:
			return nil, wrong(n,
				"a line begins with =, nn, nb, en or #")
		}
	}
	return out, lines.Err()
}

// writeLocalization writes the file anew from the texts given, section
// by section as they come.
func writeLocalization(path string, texts []entry) error {
	var b strings.Builder
	b.WriteString(fileHead)
	last := "\x00"
	for _, t := range texts {
		if t.section != last {
			fmt.Fprintf(&b, "\n\n## %s\n", t.section)
			last = t.section
		}
		fmt.Fprintf(&b, "\n= %s\nnn %s\nnb %s\nen %s\n",
			write(t.key), write(t.nn), write(t.nb), write(t.en))
	}
	return save(path, []byte(b.String()))
}
