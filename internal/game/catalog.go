package game

// The catalog (catalog_texts.go) holds each text whole, in all three
// languages. A text found there is shown as the catalog has it; one
// that is not is turned word by word (lang.go, english.go), which is
// how every text was made before and gives half-translated sentences.
// To rewrite a text, change it in localization.txt at the top of the
// project; «go run ./cmd/texts -apply» writes catalog_texts.go from it.
//
// The catalog is Go code and no file read at run time: the browser
// build goes through LLVM, which leaves embedded files behind.

// wholeText is one text: key is the text as the code has it, and nn,
// nb and en are what is shown for it in nynorsk, bokmål and English.
type wholeText struct{ key, nn, nb, en string }

func init() {
	nn, nb, en := readCatalog(catalog)
	languages[0].whole, languages[1].whole, languages[2].whole = nn, nb, en
}

// readCatalog gives the texts by their key, for each language. Nynorsk
// holds only the texts rewritten: the rest are shown as the code has
// them.
func readCatalog(texts []wholeText) (nn, nb, en map[string]string) {
	nn, nb, en = map[string]string{}, map[string]string{},
		map[string]string{}
	for _, t := range texts {
		nb[t.key], en[t.key] = t.nb, t.en
		if t.nn != "" && t.nn != t.key {
			nn[t.key] = t.nn
		}
	}
	return nn, nb, en
}
