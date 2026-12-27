package main

import (
	"regexp"

	"gehoer/internal/localization"
)

// French has a narrow space before ! ? : ; and %, and inside « », where no
// line may break, and a curled apostrophe. Whoever writes the texts has
// neither on the keyboard, so they are put in here.

const thin = string(localization.ThinSpace)

var (
	// the space before a mark: an ordinary one, or one that breaks no line
	beforeMark = regexp.MustCompile(
		`[ \x{a0}]+([!?;:»]|%(?:[^ds]|$))`)
	afterQuote = regexp.MustCompile(`«[ \x{a0}]+`)
	// l'accord, d'un: a straight apostrophe after a letter
	apostrophe = regexp.MustCompile(`(\p{L})'`)
)

// frenchSpaced gives a French text its narrow spaces and its apostrophes.
// The % of %d and %s is no per cent sign.
func frenchSpaced(s string) string {
	s = beforeMark.ReplaceAllString(s, thin+"$1")
	s = afterQuote.ReplaceAllString(s, "«"+thin)
	return apostrophe.ReplaceAllString(s, "$1’")
}
