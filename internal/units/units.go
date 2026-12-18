package units

import "gehoer/internal/settings"

// Derived unit variables initialized on package load
var (
	FontLoadSizePx   = settings.MusicFontSizePx * settings.MusicFontLoadMultiplier
	FontRenderSizePx = EmPx * settings.RaylibFontScaleFactor

	EmPx         = float32(settings.MusicFontSizePx)
	StaffSpacePx = EmPx * 0.25
)

func StaffSpacesToPixels(staffSpaces float32) float32 {
	return staffSpaces * StaffSpacePx
}
