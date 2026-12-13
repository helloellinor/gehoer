package game

// Translations gives each text as the game shows it in bokmål and in
// English: by the word lists (lang.go, english.go), as the game itself
// does it. For cmd/texts, which lays all the game's texts out to be
// read through.
func Translations(texts []string) (bokmaal, eng []string) {
	wasB, wasE := bokmal, english
	defer func() { bokmal, english = wasB, wasE }()
	setLang("bokmål")
	for _, t := range texts {
		bokmaal = append(bokmaal, tr(t))
	}
	setLang("english")
	for _, t := range texts {
		eng = append(eng, tr(t))
	}
	return
}
