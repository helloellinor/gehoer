package look

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// BlankPixels is a w × h picture filled with c.
func BlankPixels(w, h int, c rl.Color) []color.RGBA {
	px := make([]color.RGBA, w*h)
	for i := range px {
		px[i] = c
	}
	return px
}
