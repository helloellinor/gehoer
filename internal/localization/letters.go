package localization

import (
	"slices"
	"strings"
)

// Letters is every letter the game's fonts are loaded with. The fonts of
// the browser build hold these and no more (cmd/webpage, data.go).
var Letters = func() []rune {
	runes := make([]rune, 0, 240)
	for r := rune(32); r < 256; r++ {
		runes = append(runes, r)
	}
	return append(runes, '–', '×', '·', '…',
		'œ', 'Œ', 'Ÿ', '’', ThinSpace) // for French
}()

// NameLetters are those of «ehør», the name after its clef.
const NameLetters = "ehør"

// UsedLetters is every letter in the catalog, in every language, and in
// the French texts beside it.
func UsedLetters() []rune {
	var used []rune
	for _, t := range catalog {
		used = append(used, []rune(t.key+t.nn+t.nb+t.en+t.fr)...)
	}
	for _, fr := range toFrench {
		used = append(used, []rune(fr+strings.ToUpper(fr))...)
	}
	slices.Sort(used)
	return slices.Compact(used)
}
