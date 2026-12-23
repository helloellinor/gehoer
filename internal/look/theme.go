// Package look is the ground every picture in Gehør stands on: the
// colours and the theme, the build's flags, and triangles drawn in one
// call.
package look

import rl "github.com/gen2brain/raylib-go/raylib"

// The theme: light (paper and black ink) or dark (a dark room and pale
// ink). It follows the system's choice on every platform, which the
// platform tells through its Display; it is read once a frame.

// DarkMode reports whether the system asks for the dark theme; false
// where the platform does not say.
func DarkMode() bool {
	return display.DarkMode != nil && display.DarkMode()
}

// Dark is the theme now: true while it is the dark one.
var Dark bool

// White is white where white is meant (text on a coloured button, the
// light lip of a pale sticker): pure on paper, a warm ivory in the dark.
// KeyWhite is the white keys of the piano.
var White, KeyWhite rl.Color

// Ivory is the white keys in both themes: a warm ivory, which the
// piano's light shades better than a glaring white.
var Ivory = rl.NewColor(216, 210, 198, 255)

func init() { SetTheme(false) }

// FollowTheme changes the theme when the system has changed its own.
func FollowTheme() {
	if d := DarkMode(); d != Dark {
		SetTheme(d)
	}
}

// SetTheme sets the colours of the theme: dark when d.
func SetTheme(d bool) {
	Dark = d
	if !d {
		Background = rl.NewColor(250, 248, 243, 255)
		Ink = rl.NewColor(3, 3, 3, 255)
		OnInk = rl.White
		InkFill = Ink
		// dark enough for small text on a card, whose face is drawn
		// darker than ButtonFill (TestMutedText)
		Muted = rl.NewColor(54, 53, 50, 255)
		SoftInk = Muted
		Faint = rl.NewColor(190, 187, 180, 255)
		ButtonFill = rl.NewColor(235, 231, 222, 255)
		HoverFill = rl.NewColor(222, 216, 203, 255)
		OffFill = rl.NewColor(243, 241, 236, 255)
		KeyFill = rl.NewColor(253, 252, 249, 255) // a button on a panel
		BlueFill = rl.NewColor(35, 68, 157, 255)
		BlueHover = Blue
		Unknown = rl.NewColor(120, 118, 112, 38)
		StarOnInk = Star
		MainFill, OnMain = InkFill, OnInk
		Wood = rl.NewColor(74, 52, 40, 255) // dark wood
		White = rl.White
		KeyWhite = Ivory
	} else {
		Background = rl.NewColor(22, 21, 20, 255)
		// not a glaring white: the puff shows
		Ink = rl.NewColor(208, 204, 196, 255)
		OnInk = rl.NewColor(22, 21, 20, 255)
		// the name and what is filled with ink: the warm grey of the web
		// page's loading picture in the dark (web/index.html, loading.js)
		InkFill = rl.NewColor(152, 148, 140, 255)
		// pale enough for an answer that waits on the phone's panel,
		// the lightest it stands on (TestMutedText)
		Muted = rl.NewColor(204, 199, 190, 255)
		SoftInk = InkFill
		Faint = rl.NewColor(92, 89, 84, 255)
		ButtonFill = rl.NewColor(44, 42, 39, 255)
		HoverFill = rl.NewColor(58, 55, 51, 255)
		OffFill = rl.NewColor(32, 31, 29, 255)
		// a button on a panel: lighter than the panel
		KeyFill = rl.NewColor(64, 61, 57, 255)
		// darker than on paper, for White is an ivory here
		BlueFill = rl.NewColor(29, 55, 128, 255)
		BlueHover = rl.NewColor(33, 63, 146, 255)
		Unknown = rl.NewColor(152, 148, 140, 34)
		// a deep amber: reads on the pale grey fill (about 4:1)
		StarOnInk = rl.NewColor(74, 48, 0, 255)
		MainFill = rl.NewColor(172, 168, 159, 255)
		OnMain = OnStar
		Wood = rl.NewColor(196, 160, 116, 255) // light wood
		// no pure white in the dark: a warm ivory, the lit side of the ink
		White = rl.NewColor(226, 222, 213, 255)
		KeyWhite = Ivory
	}
	StaffInk = rl.Color{R: Ink.R, G: Ink.G, B: Ink.B, A: 255}
}

// HoverOf is a fill as the pointer lies on it: a touch lighter. In the
// dark only a touch, so the pale grey does not glare and its dark text
// stays easy to read.
func HoverOf(fill rl.Color) rl.Color {
	if Dark {
		return Mix(fill, rl.White, 0.1)
	}
	return Shade(fill, 1.6)
}
