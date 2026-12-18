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

	// the house fonts of the studio (see the wiki, Stilboka §12)
	fontDir = "assets/fonts/hus/"
)

// TextFontPath is the UI text font; the raylib default font is used if it is missing.
var TextFontPath = fontDir + "Ubuntu-R.ttf"

// ButtonFontPath is the text on buttons: the same family, a step heavier.
var ButtonFontPath = fontDir + "Ubuntu-M.ttf"

// TitleFontPath is for titles and the big words of the game: Union Gothic, wide.
var TitleFontPath = fontDir + "UnionGothic-Vid.ttf"

// DigitFontPath is for scores and counts: the dot font Ndot 57.
var DigitFontPath = fontDir + "Ndot-57.otf"

// The rhythm tempo the player may set on the rhythm screen, beats a
// minute: from RhythmBpmMin to RhythmBpmMax, RhythmBpmStep a press.
// Each stage starts at its own tempo (drill.Rstage.Bpm), 56 to 80.
const (
	RhythmBpmMin  = 40
	RhythmBpmMax  = 120
	RhythmBpmStep = 4
)
