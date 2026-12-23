package notation

const (
	// musicFontSizePx is the em size of the music font in pixels (1 em
	// = 4 staff spaces).
	musicFontSizePx = 80
	// musicFontLoadMultiplier scales the atlas so glyphs stay sharp on
	// HiDPI screens.
	musicFontLoadMultiplier = 8
	// raylibFontScaleFactor: raylib font size is the line height
	// (ascent - descent). Leland has ascent 2012 and descent -2012 on a
	// 1000 unit em, so line height = 4.024 em.
	raylibFontScaleFactor = 4.024
)

// Derived unit variables initialized on package load
var (
	fontLoadSizePx   = musicFontSizePx * musicFontLoadMultiplier
	fontRenderSizePx = emPx * raylibFontScaleFactor

	emPx         = float32(musicFontSizePx)
	staffSpacePx = emPx * 0.25
)

// StaffSpacesToPixels turns a measure in staff spaces into pixels, on a
// staff that is not zoomed.
func StaffSpacesToPixels(staffSpaces float32) float32 {
	return staffSpaces * staffSpacePx
}
