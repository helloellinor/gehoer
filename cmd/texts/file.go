package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// localization.txt, at the top of the project, is where the texts are
// rewritten: the game's, and the two web pages'. Each text is five
// lines:
//
//	= Kjapp deg!
//	nn Kjapp deg!
//	nb Kjapp deg!
//	en Hurry up!
//	fr Plus vite !
//
// The «=» line is the text as the code has it, and is how the text is
// found; it is left alone. The other four are what is shown, and are
// free to rewrite. A «##» line names the file the texts under it come
// from; any other «#» line is a note.
const localizationFile = "localization.txt"

const fileHead = `# Gehør's texts: the game's, and the two web pages'.
#
# Each text is five lines. The line with = is the text as the code has
# it: leave that one alone. Rewrite the other four freely:
#
#   nn  what is shown in nynorsk
#   nb  what is shown in bokmål
#   en  what is shown in English
#   fr  what is shown in French; - where it has none yet, which -check
#       does not let through
#
# In French, write plain spaces and apostrophes: the narrow space before
# ! ? : ; and % and inside « », and the curled ’, are put in by the
# command under here. The player is «tu».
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
	fr      string // "" till someone has written it
}

// noFrench stands in the file for a text that has no French yet.
const noFrench = "-"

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
			out = append(out, entry{section, k, k, k, k, ""})
			now = &out[len(out)-1]
		case now == nil:
			return nil, wrong(n, "a text must begin with a = line")
		case mark == "nn":
			now.nn = read(rest)
		case mark == "nb":
			now.nb = read(rest)
		case mark == "en":
			now.en = read(rest)
		case mark == "fr":
			if now.fr = ""; rest != noFrench {
				now.fr = frenchSpaced(read(rest))
			}
		default:
			return nil, wrong(n,
				"a line begins with =, nn, nb, en, fr or #")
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
		fr := noFrench
		if t.fr != "" {
			fr = write(t.fr)
		}
		fmt.Fprintf(&b, "\n= %s\nnn %s\nnb %s\nen %s\nfr %s\n",
			write(t.key), write(t.nn), write(t.nb), write(t.en), fr)
	}
	return save(path, []byte(b.String()))
}
