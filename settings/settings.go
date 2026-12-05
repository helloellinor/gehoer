package settings

const (
	// MusicFontSizePx is the em size of the music font in pixels (1 em = 4 staff spaces).
	MusicFontSizePx = 80
	// MusicFontLoadMultiplier scales the atlas so glyphs stay sharp on HiDPI screens.
	MusicFontLoadMultiplier = 8
	// RaylibFontScaleFactor: raylib font size is the line height (ascent - descent).
	// Leland has ascent 2012 and descent -2012 on a 1000 unit em, so line height = 4.024 em.
	RaylibFontScaleFactor    = 4.024
	GridSpacingInStaffSpaces = 2

	textFontPathDesktop = "/System/Library/Fonts/Supplemental/Arial.ttf"
)

// TextFontPath is the UI text font; the raylib default font is used if it is missing.
var TextFontPath = textFontPathDesktop
