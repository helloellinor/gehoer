package game

import (
	"strings"

	"gehoer/internal/look"
	"gehoer/internal/voice"
)

// PreviewPraise shows a right answer with text written out as its praise,
// for looking at where the praise stands: among the fewest buttons there
// are or the most. Of a text there is no room for the first part is shown.
// With the most buttons the note is the highest asked.
func PreviewPraise(g *Game, most bool, text string) {
	FitScreen()   // the window may be another than the last one drawn
	g.band.Jump() // in its place at once
	choice, root := 0, 30
	if most {
		g.Group = 0 // the intervals', whatever was open before
		g.startLesson(-1, 0)
		choice, root = len(g.q.lesson.Choices)-1, 34
	} else {
		g.startLesson(0, 0)
	}
	g.askOn(choice, root-g.q.shift())
	g.q.unlockAt = 0
	g.answer(g.q.Choice)

	text = g.Tr(text)
	const size = 40 // asked for; upright the room has its own
	if !g.flashFits(text, size) {
		// its first part, as voice.FlashSaid has it
		text, _, _ = strings.Cut(text, ",")
		text += ","
	}
	g.stage.Popups = nil // no points on their way up either
	const ago = 4        // written out long since, and standing
	g.flashWords(text, voice.Style{Color: look.Right, Size: size,
		Level: 2}, look.Seconds()-ago)
	g.stage.Hold(3 * ago)
}
