package chips

import (
	"gehoer/internal/control"
	"gehoer/internal/kit"
	"gehoer/internal/layout"
	"gehoer/internal/menus"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the stars are counted, on both screens: won stars fly there
// (starCentre in package game).

// starCells is how many digits the stars have room for: a star won in a run
// moves nothing.
func (v View) starCells() int { return max(3, kit.Cells(v.Stars)) }

// StarRect is the phone's star chip b fitted to how many stars there are
// now.
func (v View) StarRect(b control.Button) rl.Rectangle {
	return layout.FitStars(b, v.digitRoom(v.starCells(), 30))
}

// RowStarsWidth is how wide the star and its number are in the Mac's row.
func (v View) RowStarsWidth() float32 {
	return 2*menus.MacGlyph + 12 +
		v.digitRoom(v.starCells(), menus.MacDigits)
}
