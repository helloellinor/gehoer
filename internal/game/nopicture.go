package game

import "gehoer/internal/drill"

// NoPicture is what the player is told when there is nothing to draw on,
// and the word on the button that closes the game, in the language the
// game would have started in. No Game is made for it: that takes a
// picture. lost says that there was one, and that it went away while the
// game was open.
//
// Only Android asks (cmd/gehoer/main_android.go), and shows it in a
// dialog of its own.
func NoPicture(p Platform, lost bool) (text, button string) {
	platform = p
	copySaved() // before anything saved is read
	tongue := tongueAtStart(drill.LoadProgress(), p)
	text = "Gehør får ikkje til å vise noko på denne telefonen, " +
		"og må lukke seg."
	if lost {
		text = "Gehør mista biletet og må lukke seg. Det du har " +
			"gjort, er lagra. Opne spelet på nytt."
	}
	return tongue.Tr(text), tongue.Tr("Lukk Gehør")
}
