package game

import (
	"gehoer/internal/renderer"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The theme: light (paper and black ink) or dark (a dark room and pale
// ink). It follows the system's choice on every platform: DarkMode is set
// by the Mac, Android and web builds, and read once a frame.

// DarkMode reports whether the system asks for the dark theme.
var DarkMode = func() bool { return false }

var darkTheme bool

// colWhite is white where white is meant (text on a coloured button, the
// light lip of a pale sticker): pure on paper, a warm ivory in the dark.
// colKeyWhite is the white keys of the piano.
var colWhite, colKeyWhite rl.Color

// keyIvory is the white keys in both themes: a warm ivory, which the
// piano's light shades better than a glaring white.
var keyIvory = rl.NewColor(216, 210, 198, 255)

func init() { setTheme(false) }

// followTheme changes the theme when the system has changed its own.
func followTheme() {
	if d := DarkMode(); d != darkTheme {
		setTheme(d)
	}
}

func setTheme(d bool) {
	darkTheme = d
	if !d {
		colBackground = rl.NewColor(250, 248, 243, 255)
		colInk = rl.NewColor(3, 3, 3, 255)
		colOnInk = rl.White
		colInkFill = colInk
		colMuted = rl.NewColor(120, 118, 112, 255)
		colFaint = rl.NewColor(190, 187, 180, 255)
		colButton = rl.NewColor(235, 231, 222, 255)
		colHover = rl.NewColor(222, 216, 203, 255)
		colOff = rl.NewColor(243, 241, 236, 255)
		colKey = rl.NewColor(253, 252, 249, 255) // a button on a panel
		colUnknown = rl.NewColor(120, 118, 112, 38)
		colStarOnInk = colStar
		woodColor = rl.NewColor(74, 52, 40, 255) // dark wood
		colWhite = rl.White
		colKeyWhite = keyIvory
	} else {
		colBackground = rl.NewColor(22, 21, 20, 255)
		colInk = rl.NewColor(208, 204, 196, 255) // not a glaring white: the puff shows
		colOnInk = rl.NewColor(22, 21, 20, 255)
		// the name and what is filled with ink: the warm grey of the web
		// page's loading picture in the dark (web/index.html, loading.js)
		colInkFill = rl.NewColor(152, 148, 140, 255)
		colMuted = rl.NewColor(152, 148, 140, 255)
		colFaint = rl.NewColor(92, 89, 84, 255)
		colButton = rl.NewColor(44, 42, 39, 255)
		colHover = rl.NewColor(58, 55, 51, 255)
		colOff = rl.NewColor(32, 31, 29, 255)
		colKey = rl.NewColor(64, 61, 57, 255) // a button on a panel: lighter than the panel
		colUnknown = rl.NewColor(152, 148, 140, 34)
		colStarOnInk = rl.NewColor(74, 48, 0, 255)  // a deep amber: reads on the pale grey fill (about 4:1)
		woodColor = rl.NewColor(196, 160, 116, 255) // light wood
		// no pure white in the dark: a warm ivory, the lit side of the ink
		colWhite = rl.NewColor(226, 222, 213, 255)
		colKeyWhite = keyIvory
	}
	staffInk = renderer.Color{R: colInk.R, G: colInk.G, B: colInk.B, A: 255}
}

// hoverOf is a fill as the pointer lies on it: a touch lighter. In the
// dark only a touch, so the pale grey does not glare and its dark text
// stays easy to read.
func hoverOf(fill rl.Color) rl.Color {
	if darkTheme {
		return mix(fill, rl.White, 0.1)
	}
	return shade(fill, 1.6)
}
