package main

// How many entries a document may have. One of 8 MB can hold more than a
// million cards or records with next to nothing in them, and each takes
// far more room in memory than in the document: eight accounts that sent
// such ones took 1.4 GB. The lines of a log have a limit of their own
// (maxLogLines).
//
// No player comes near it. There is one card for each thing to learn, some
// thousands with nine fields each, and the rest is a few records for each
// lesson and one test a week. Everything there is and fifty years of tests
// are 137 000 (TestNobodyHasTooManyEntries).

import "strings"

const mostEntries = 200_000

// tooManyEntries tells whether a document as it is sent has more. An entry
// has a comma after it, all but the last, so commas are what is counted,
// before anything is made of them.
func tooManyEntries(raw []byte) bool {
	if len(raw) < mostEntries {
		return false
	}
	if commasOutside(raw) > mostEntries {
		return true // fields and files, or no document at all
	}
	d, err := readDocument(raw)
	return err == nil && d.tooManyEntries()
}

// tooManyEntries is the same for a document that is read already. Only the
// files that are read count: any other is but a text here.
func (d document) tooManyEntries() bool {
	n := len(d.rest) + len(d.files)
	for _, name := range []string{progressKey, cardsKey, earnedKey} {
		n += strings.Count(d.files[name], ",")
	}
	return n > mostEntries
}

// commasOutside counts the commas in JSON that are in no string.
func commasOutside(raw []byte) (n int) {
	inside := false
	for i := 0; i < len(raw); i++ {
		switch c := raw[i]; {
		case c == '"':
			inside = !inside
		case !inside && c == ',':
			n++
		case inside && c == '\\':
			i++ // what comes next ends no string
		}
	}
	return n
}
