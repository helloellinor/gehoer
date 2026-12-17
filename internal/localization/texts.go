package localization

// Translations gives each text as the game shows it in bokmål and in
// English: by the word lists (lang.go, english.go), as the game itself
// does it. For cmd/texts, which lays all the game's texts out to be
// read through.
func Translations(texts []string) (nb, eng []string) {
	for _, t := range texts {
		nb = append(nb, Bokmal.Tr(t))
		eng = append(eng, English.Tr(t))
	}
	return
}
