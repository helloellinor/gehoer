package game

import (
	"fmt"
	"strings"

	"gehoer/internal/bake"
	"gehoer/internal/commons"
	"gehoer/internal/praise"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// shapesMadeEarly: the game's hearts are there when a run begins, and the
// note of ×5 when the combo comes to it. Worked out the moment they are
// first shown, they come late, or in another shape for a while. It needs a
// window, so TestMain runs it; it returns what went wrong, or "".
func shapesMadeEarly() string {
	was := bake.WaitForPictures
	bake.WaitForPictures = true // counted by bake.WorkedOut
	defer func() { bake.WaitForPictures = was }()
	p := new(fakePlatform).Platform()
	p.AfterDraw = func() {
		if oneSizeShots {
			oneSizeShot = rl.LoadImageFromScreen()
		}
	}
	g, done, fault := hiddenGame(p)
	defer done()
	if fault != "" {
		return fault
	}
	draw := func(frames int) {
		for range frames {
			FitScreen()
			if g.Screen == commons.ScreenExercise {
				g.syncChoiceButtons()
				g.renderPiano()
			}
			g.Draw()
		}
	}

	seen := len(bake.WorkedOut())
	PreviewGame(g)
	draw(1)
	for _, p := range bake.WorkedOut()[seen:] {
		if strings.Contains(p, "heart-field") {
			return "the hearts are made once they are shown: " + p
		}
	}

	PreviewStreak(g, praise.ComboSteps[2]) // ×4
	draw(60)                               // one thing is made a frame
	seen = len(bake.WorkedOut())
	PreviewStreak(g, praise.ComboSteps[3]) // ×5
	draw(1)
	if late := bake.WorkedOut()[seen:]; len(late) > 0 {
		return fmt.Sprint("made once ×5 is shown: ", late)
	}
	oneSizeMade = makeOneSize(g) // for TestOneSize
	return ""
}
