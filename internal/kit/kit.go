// Package kit is what every screen of the game draws and sounds with:
// the fonts and the text drawn in them, the name on the home screen, the
// engraver, the player and its clips. It knows nothing of the game.
package kit

import (
	"gehoer/internal/engraver"
	"gehoer/internal/localization"
	"gehoer/internal/renderer"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Kit is what every screen draws and sounds with: the fonts, the
// engraver, the player. A method on Kit cannot reach the lesson, the
// score or the screen. The game's core embeds one, so g.Text and the
// rest are called on the game itself.
type Kit struct {
	Engraver *engraver.Engraver
	Renderer renderer.Renderer
	Buffer   *renderer.CommandBuffer
	Player   *sound.Player
	Loc      *localization.Localization
	// the language the game is shown in (internal/localization, lang.go)
	Tongue *localization.Language

	TextFont   rl.Font
	ButtonFont rl.Font
	TitleFont  rl.Font
	DigitFont  rl.Font
	BigFont    rl.Font // digits only, for the large score at the end
	ClefFont   rl.Font // the G clef that stands for the G of the name
	LogoFont   rl.Font // the name's own cut of Union Gothic
	LogoBig    rl.Font // the same, large, for painting the puffy name
	ClefBig    rl.Font // the clef, large, for the same
	RhythmFont rl.Font // the rhythm's notes (internal/rhythm, notes.go)
	logoCache  map[[3]float32]puffed
	logoHalo   struct {
		key  [6]float32
		tex  rl.RenderTexture2D
		w, h float32
	}

	Click   *sound.Clip // the knock of a wrong answer
	Pop     *sound.Clip // the pop of a right one, with its confetti
	Twinkle *sound.Clip // the glassy twinkle of a won star
}

// Tr gives the text, which is nynorsk, in the language shown.
func (k *Kit) Tr(s string) string { return k.Tongue.Tr(s) }
