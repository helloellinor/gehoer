package chips

import (
	"strconv"

	"gehoer/internal/control"
	"gehoer/internal/layout"
	"gehoer/internal/menus"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the stars are counted, on both screens: won stars fly there
// (starCentre in package game).

// StarRect is the phone's star chip b fitted to how many stars there are
// now.
func (v View) StarRect(b control.Button) rl.Rectangle {
	return layout.FitStars(b, v.WidthIn(v.DigitFont,
		strconv.Itoa(v.Stars), 30))
}

// RowStarsWidth is how wide the star and its number are in the Mac's row.
func (v View) RowStarsWidth() float32 {
	return 2*menus.MacGlyph + 12 +
		v.WidthIn(v.DigitFont, strconv.Itoa(v.Stars), menus.MacDigits)
}
