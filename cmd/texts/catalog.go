package main

import (
	"fmt"
	"go/format"
	"strconv"
	"strings"
	"unicode/utf8"
)

const catalogFile = "internal/localization/catalog_texts.go"

const catalogHead = `package localization

// The game's texts, whole, in its four languages. Made from
// localization.txt by «go run ./cmd/texts -apply»: rewrite a text
// there, not here.

var catalog = []wholeText{`

// textRoom is how many columns a piece of a text may take in the catalog,
// quotes and all: a line has 80, a tab counted as four, less the two tabs
// and «key: » before the piece and the « +» after it.
const textRoom = 80 - 13 - 2

// folded gives s as a string of Go code. One too long for a line is cut
// after a space into pieces joined by +, a line for each. The compiler
// joins them again, so the program has the text whole.
func folded(s string) string {
	var pieces []string
	piece := ""
	for _, word := range strings.SplitAfter(s, " ") {
		longer := strconv.Quote(piece + word)
		if piece != "" && utf8.RuneCountInString(longer) > textRoom {
			pieces = append(pieces, strconv.Quote(piece))
			piece = ""
		}
		piece += word
	}
	pieces = append(pieces, strconv.Quote(piece))
	return strings.Join(pieces, " +\n\t\t\t")
}

// writeCatalog writes internal/localization/catalog_texts.go from the game's
// texts of the file.
func writeCatalog(texts []entry) error {
	var b strings.Builder
	b.WriteString(catalogHead)
	last := ""
	field := func(name, s string) {
		fmt.Fprintf(&b, "\t\t%s: %s,\n", name, folded(s))
	}
	for _, t := range texts {
		if t.section != last {
			fmt.Fprintf(&b, "\n\t// ---- %s ----\n", t.section)
			last = t.section
		}
		b.WriteString("\n\t{\n")
		field("key", t.key)
		field("nn", t.nn)
		field("nb", t.nb)
		field("en", t.en)
		field("fr", t.fr)
		b.WriteString("\t},\n")
	}
	b.WriteString("}\n")
	src, err := format.Source([]byte(b.String())) // as gofmt lays it out
	if err != nil {
		return err
	}
	return save(catalogFile, src)
}
