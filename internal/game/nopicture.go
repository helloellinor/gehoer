package game

import (
	"fmt"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
)

// What the player is told when there can be no game. Each gives the text
// and the word on the button that closes the app, in the language the game
// would have started in. No Game is made for them: that takes a picture,
// and the game's files.
//
// Only Android asks (cmd/gehoer/main_android.go), and shows them in a
// dialog of its own.

// NoPicture is for when there is nothing to draw on. lost says that there
// was, and that it went away while the game was open.
func NoPicture(p Platform, lost bool) (text, button string) {
	tr := languageAlone(p).Tr
	text = "Gehør får ikkje til å vise noko på denne telefonen, " +
		"og må lukke seg."
	if lost {
		text = "Gehør mista biletet og må lukke seg. Det du har " +
			"gjort, er lagra. Opne spelet på nytt."
	}
	return tr(text), tr("Lukk Gehør")
}

// NoRoom is for when the phone is too full for the game's files:
// megabytes is what must be freed.
func NoRoom(p Platform, megabytes int) (text, button string) {
	tr := languageAlone(p).Tr
	return fmt.Sprintf(tr("Telefonen er full, og Gehør får ikkje plass "+
		"til filene sine. Frigjer %d MB og opne spelet på nytt. "+
		"Det du har gjort, er lagra."), megabytes), tr("Lukk Gehør")
}

// NoFiles is for when the game's files are there and cannot be read.
func NoFiles(p Platform) (text, button string) {
	tr := languageAlone(p).Tr
	return tr("Gehør får ikkje lese filene sine og må lukke seg. " +
		"Start telefonen på nytt, og opne spelet igjen. " +
		"Det du har gjort, er lagra."), tr("Lukk Gehør")
}

// languageAlone is the language the game would have started in.
func languageAlone(p Platform) *localization.Language {
	platform = p
	copySaved() // before anything saved is read
	return tongueAtStart(drill.LoadProgress(), p)
}
