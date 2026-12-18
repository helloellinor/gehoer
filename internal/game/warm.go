package game

import "gehoer/internal/piano"

// warm makes, under the loading picture, what would else be made the
// first time it is shown: each of these stopped the game for a moment
// right when something new came (a first spark, a first time band, the
// first rhythm). Called once from New.
func (g *Game) warm() {
	loadPuffShader()   // every button
	loadSugarShader()  // the candy balls and stars
	loadBandShader()   // the time band
	loadSparkShader()  // the sparks of a right answer
	piano.LoadShader() // the piano
	if gpuMetal {
		loadMetalShader() // the metal's light
	}
	g.noteFont() // the rhythm's notes
}
