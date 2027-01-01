// Package effects is what flashes and flies over the screen for a moment,
// and the looks that go with praise. It is given every place as a point
// or a rectangle, and knows nothing of the game.
//
//	stage.go         Stage: sparks, flying stars, the sounds due with
//	                 them, and the picture's own shake and jump
//	popup.go         words that flash, letter by letter, and rising points
//	burn.go          words burnt into the piano's wood
//	leads.go        the sparks and the look of each lead of the praise
//	moods.go         the colour and the size of each level of luck
//	sparks.go        the sparks, drawn by the graphics card in one call
//	timeband.go      the clock along the bottom of the answer panel
//	struckdigits.go  the score's digits struck into metal
//
// The shaders are loaded under the loading picture (LoadSparkShader,
// LoadBandShader), so none is built in the middle of a game.
package effects
