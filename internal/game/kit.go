package game

import (
	"gehoer/internal/engraver"
	"gehoer/internal/localization"
	"gehoer/internal/renderer"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// kit is what every screen draws and sounds with: the fonts, the
// engraver, the player. It knows nothing of the game: a method on kit
// cannot reach the lesson, the score or the screen. Game has one, so
// g.text and the rest are called as before.
type kit struct {
	engraver *engraver.Engraver
	renderer renderer.Renderer
	buffer   *renderer.CommandBuffer
	player   *sound.Player
	loc      *localization.Localization
	// the language the game is shown in (internal/localization, lang.go)
	tongue *localization.Language

	textFont   rl.Font
	buttonFont rl.Font
	titleFont  rl.Font
	digitFont  rl.Font
	bigFont    rl.Font // digits only, for the large score at the end
	clefFont   rl.Font // the G clef that stands for the G of the name
	logoFont   rl.Font // the name's own cut of Union Gothic
	logoBig    rl.Font // the same, large, for painting the puffy name
	clefBig    rl.Font // the clef, large, for the same
	rhythmFont rl.Font // the rhythm's notes (rhythmnotes.go)
	logoCache  map[[3]float32]puffed
	logoHalo   struct {
		key  [6]float32
		tex  rl.RenderTexture2D
		w, h float32
	}

	click   *sound.Clip // the knock of a wrong answer
	pop     *sound.Clip // the pop of a right one, with its confetti
	twinkle *sound.Clip // the glassy twinkle of a won star
}

// tr gives the text, which is nynorsk, in the language shown.
func (k *kit) tr(s string) string { return k.tongue.Tr(s) }
