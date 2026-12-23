package material

import (
	"image/color"
	"math"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Ink blown up like a balloon and lit from the top left: how the clef on
// the app's icon is made (internal/dev/icon.go).

// PuffPixels blows up ink, given as its coverage, w × h, like the sugar:
// a round cushion over each stroke, as high as the stroke is wide, and
// smoothed over smooth pixels. In black it becomes glossy, like liquorice:
// every stroke gets its own shine along its lit side; the dark theme's
// grey is shaded both ways, as the sugar is.
func PuffPixels(cover []float64, w, h, smooth int,
	ink rl.Color) []color.RGBA {
	height := puffHeight(cover, w, h)
	// smoothed a little, so the light runs evenly along each stroke
	height = boxBlur(boxBlur(height, w, h, smooth), w, h, smooth)
	return litInk(cover, height, w, h, ink)
}

// puffHeight is how high the ink stands when it is blown up like a
// balloon (Balloon in ~/snoggvev/pute): round over every stroke, with no
// ridge and no flat top, at 0.7 of its full height. web/puff-worker.js
// does the same.
func puffHeight(cover []float64, w, h int) []float64 {
	mask := make([]bool, w*h)
	for i, c := range cover {
		mask[i] = c >= 0.5
	}
	height := make([]float64, w*h)
	for i, v := range balloon(mask, w, h) {
		if mask[i] {
			height[i] = 2 * math.Sqrt(v) * balloonLift
		}
	}
	return height
}

// balloonLift is how high the balloon stands, of its full height (a round
// stroke): a little lower, so the light and the shade stay mild.
const balloonLift = 0.7

// litInk is the ink as pixels, standing as high as height has it and lit
// from the top left.
func litInk(cover, height []float64, w, h int, ink rl.Color) []color.RGBA {
	at := func(x, y int) float64 {
		x, y = max(0, min(w-1, x)), max(0, min(h-1, y))
		return height[y*w+x]
	}
	lx, ly, lz := norm(-0.45, -0.6, 0.66)
	hx, hy, hz := norm(lx, ly, lz+1)
	// a dark ink has no darker side: its light side is lifted instead; a
	// light one (the dark theme's grey, white letters) is shaded both ways,
	// as the sugar is. By the ink, not the theme: white letters in the
	// light theme would else be white all over.
	shades := [][3]float64{
		Light(ink, 0), Light(ink, 0.04),
		Light(ink, 0.16), Light(ink, 0.34),
	}
	if lum := 0.2126*float64(ink.R) + 0.7152*float64(ink.G) +
		0.0722*float64(ink.B); lum >= 100 {
		shades = [][3]float64{
			Dark(ink, 0.42), Dark(ink, 0.12),
			Light(ink, 0), Light(ink, 0.3),
		}
	}
	stops := []float64{0, 0.35, 0.75, 1}
	px := look.BlankPixels(w, h, rl.NewColor(ink.R, ink.G, ink.B, 0))
	for y := range h {
		for x := range w {
			i := y*w + x
			if cover[i] <= 0 {
				continue
			}
			col := Light(ink, 0)
			if cover[i] >= 0.5 {
				gx := (at(x+1, y) - at(x-1, y)) / 2
				gy := (at(x, y+1) - at(x, y-1)) / 2
				nx, ny, nz := norm(-gx, -gy, 1)
				diffuse := math.Max(0, nx*lx+ny*ly+nz*lz)
				spec := math.Pow(
					math.Max(0, nx*hx+ny*hy+nz*hz), 50)
				col = Ramp(shades, stops, diffuse)
				back := math.Max(0, ny) * (1 - nz) * 0.18
				for c, v := range col {
					col[c] += (1 - v) * (spec*0.8 + back)
				}
			}
			to := func(v float64) uint8 {
				return uint8(math.Min(255, v*255+0.5))
			}
			px[i] = color.RGBA{to(col[0]), to(col[1]), to(col[2]),
				uint8(cover[i]*255 + 0.5)}
		}
	}
	return px
}
