package game

import (
	"fmt"
	"image/color"

	"gehoer/internal/files"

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

// bakedTexture is the baked picture name, w × h, as a texture, read by
// raylib's own reader in C: Go's png reader took 60–80 ms for one map
// of 512 × 512 in the browser (Sak 238). Only a file that holds the
// whole picture; 0 when there is none, or while baking.
func bakedTexture(name string, w, h int) rl.Texture2D {
	if bakeDir != "" {
		return rl.Texture2D{}
	}
	if bakedList == nil {
		readBakedList()
	}
	key := fmt.Sprintf("%s-%s-%dx%d", name, metalMark(), w, h)
	b, ok := bakedList[key]
	if !ok || b.x != 0 || b.y != 0 || b.w != w || b.h != h {
		return rl.Texture2D{}
	}
	data, err := files.Read(b.file)
	if err != nil || len(data) == 0 {
		return rl.Texture2D{}
	}
	img := rl.LoadImageFromMemory(".png", data, int32(len(data)))
	defer rl.UnloadImage(img)
	if int(img.Width) != w || int(img.Height) != h {
		return rl.Texture2D{}
	}
	return rl.LoadTextureFromImage(img)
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
