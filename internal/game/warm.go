package game

import (
	"gehoer/internal/effects"
	"gehoer/internal/material"
	"gehoer/internal/piano"
)

// warm makes, under the loading picture, what would else be made the
// first time it is shown: each of these stopped the game for a moment
// right when something new came (a first spark, a first time band, the
// first rhythm). Called once from New.
func (g *Game) warm() {
	material.LoadPuffShader()  // every button
	material.LoadSugarShader() // the candy balls and stars
	effects.LoadBandShader()   // the time band
	effects.LoadSparkShader()  // the sparks of a right answer
	piano.LoadShader()         // the piano
	if material.GpuMetal {
		material.LoadMetalShader() // the metal's light
	}
	g.rhythmPage.NoteFont() // the rhythm's notes
}
