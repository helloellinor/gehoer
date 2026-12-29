package localization

// The catalog (catalog_texts.go) holds each text whole, in all four
// languages. A text found there is shown as the catalog has it; one
// that is not is turned word by word (lang.go, english.go), which is
// how every text was made before and gives half-translated sentences.
// French never is: it takes a text whole or in whole parts (french.go).
// To rewrite a text, change it in localization.txt at the top of the
// project; «go run ./cmd/texts -apply» writes catalog_texts.go from it.
//
// The catalog is Go code and no file read at run time: the browser
// build goes through LLVM, which leaves embedded files behind.

// wholeText is one text: key is the text as the code has it, and nn,
// nb, en and fr are what is shown for it in nynorsk, bokmål, English and
// French.
type wholeText struct{ key, nn, nb, en, fr string }

func init() {
	nn, nb, en := readCatalog(catalog)
	Nynorsk.whole, Bokmal.whole, English.whole = nn, nb, en
	for key, word := range englishAlone {
		en[key] = word
	}
	readFrench(catalog)
}

// readCatalog gives the texts by their key, for each language with a word
// list to fall back on; readFrench does the same for French. Nynorsk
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
