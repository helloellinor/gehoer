package main

import (
	"fmt"
	"go/format"
	"os"
	"strconv"
	"strings"
)

const catalogFile = "internal/localization/catalog_texts.go"

const catalogHead = `package localization

// The game's texts, whole, in its three languages. Made from
// localization.txt by «go run ./cmd/texts -apply»: rewrite a text
// there, not here.

var catalog = []wholeText{`

// writeCatalog writes internal/localization/catalog_texts.go from the game's
// texts of the file.
func writeCatalog(texts []entry) error {
	var b strings.Builder
	b.WriteString(catalogHead)
	last := ""
	field := func(name, s string) {
		fmt.Fprintf(&b, "\t\t%s: %s,\n", name, strconv.Quote(s))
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
		b.WriteString("\t},\n")
	}
	b.WriteString("}\n")
	src, err := format.Source([]byte(b.String())) // as gofmt lays it out
	if err != nil {
		return err
	}
	return os.WriteFile(catalogFile, src, 0o644)
}
