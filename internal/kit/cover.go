package kit

import (
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Coverage is how much of each pixel a shape covers, from 0 to 1, row by
// row. It is what the metals are made from: a shape has no colour before
// it is puffed.

// CoverOf is the coverage of what paint paints into a clear picture of
// w × h pixels.
func CoverOf(w, h int, paint func(img *rl.Image)) []float64 {
	img := rl.GenImageColor(w, h, rl.Blank)
	paint(img)
	pixels := rl.LoadImageColors(img)
	cover := make([]float64, w*h)
	for i := range cover {
		cover[i] = float64(pixels[i].A) / 255
	}
	rl.UnloadImageColors(pixels)
	rl.UnloadImage(img)
	return cover
}

// PillCover is the coverage of a pill lying in a picture of w × h pixels:
// all that is within radius of the line from (x0, y) to (x1, y), with an
// edge soft over one pixel. It is reckoned, as drawing one into an image
// has failed in the browser.
func PillCover(w, h int, x0, x1, y, radius float64) []float64 {
	cover := make([]float64, w*h)
	for row := range h {
		for col := range w {
			// the middle of the pixel
			px, py := float64(col)+0.5, float64(row)+0.5
			dx := math.Max(0, math.Max(x0-px, px-x1))
			d := math.Hypot(dx, py-y) - radius
			cover[row*w+col] = math.Min(1, math.Max(0, 0.5-d))
		}
	}
	return cover
}

// Over is the pixel top laid over the pixel under: as much of under is
// seen as top does not cover.
func Over(top, under color.RGBA) color.RGBA {
	a := float64(top.A) / 255
	mix := func(t, u uint8) uint8 {
		return uint8(float64(t)*a + float64(u)*(1-a) + 0.5)
	}
	alpha := float64(top.A) + float64(under.A)*(1-a) + 0.5
	return color.RGBA{
		R: mix(top.R, under.R), G: mix(top.G, under.G),
		B: mix(top.B, under.B), A: uint8(math.Min(255, alpha)),
	}
}
