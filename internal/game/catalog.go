package game

// The catalog (catalog_texts.go) holds each text whole, in all three
// languages. A text found there is shown as the catalog has it; one
// that is not is turned word by word (lang.go, english.go), which is
// how every text was made before and gives half-translated sentences.
// To rewrite a text, change it in catalog_texts.go. cmd/texts writes
// that file anew, keeping what it holds and adding the texts it lacks.
//
// The catalog is Go code and no file read at run time: the browser
// build goes through LLVM, which leaves embedded files behind.

// wholeText is one text: nn as the code has it, which is the key, and
// what is shown for it in bokmål and in English.
type wholeText struct{ nn, nb, en string }

func init() {
	languages[1].whole, languages[2].whole = readCatalog(catalog)
}

// readCatalog gives the texts by their nynorsk, for each language.
func readCatalog(texts []wholeText) (nb, en map[string]string) {
	nb, en = map[string]string{}, map[string]string{}
	for _, t := range texts {
		nb[t.nn], en[t.nn] = t.nb, t.en
	}
	return nb, en
}
