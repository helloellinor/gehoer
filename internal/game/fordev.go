package game

import (
	"gehoer/internal/menus"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The developer tools (internal/dev) paint the game's own glyphs into
// pictures: the chips' icons for Gehørsanalyse, and a sheet of the
// metals to choose a look from. They must be the very glyphs the game
// draws, so dev calls the game's drawing through the thin wrappers
// below instead of copying it. Each only passes its call on; the game
// itself keeps calling the unexported names.

// FlameColours returns the colours of the streak's flame: the flame
// itself, red, and the yellow core drawn over it.
func FlameColours() (flame, core rl.Color) { return colFlame, colFlameCore }

// ComboColour is the colour of the score's note at combo tier c, 1 to 5
// and above (comboColour, scorechip.go). now only matters above 5, where
// the rainbow's hue runs round with the time.
func ComboColour(c int, now float64) rl.Color { return comboColour(c, now) }

// DrawCardStack draws the glyph for questions, two cards, with the front
// one's top left corner at (x, y), each cw by ch; k scales the step
// between them and their corners (menus.DrawCardStack, the lesson
// list's).
func DrawCardStack(x, y, cw, ch, k float32) {
	menus.DrawCardStack(x, y, cw, ch, k)
}

// DrawMedal draws a won medal centred on (cx, cy) with radius r. metal
// counts from the lowest: 0 bronze, 1 silver, 2 gold (menus.DrawMedal,
// the collection's).
func DrawMedal(cx, cy, r float32, metal int) {
	menus.DrawMedal(cx, cy, r, menus.MedalBronze+metal)
}
