package game

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// blankPixels is a w × h picture filled with c.
func blankPixels(w, h int, c rl.Color) []color.RGBA {
	px := make([]color.RGBA, w*h)
	for i := range px {
		px[i] = c
	}
	return px
}

// pixelTexture makes a texture of the picture px, w wide, in one go: one
// call into raylib for the whole picture, not one for every pixel.
func pixelTexture(w, h int, px []color.RGBA) rl.Texture2D {
	img := rl.GenImageColor(w, h, rl.Blank)
	t := rl.LoadTextureFromImage(img)
	rl.UnloadImage(img)
	rl.UpdateTexture(t, px)
	return t
}
