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
// a round cushion over each stroke, as high as the stroke is wide (depth
// is not used), lit from the top left. In black it becomes glossy, like
// liquorice: every stroke gets its own shine along its lit side; the dark
// theme's grey is shaded both ways, as the sugar is.
func PuffPixels(cover []float64, W, H int, depth float64, smooth int,
	ink rl.Color) []color.RGBA {
	_ = depth
	height := puffHeight(cover, W, H, balloonOfKit)
	// smoothed a little, so the light runs evenly along each stroke
	height = blurOfKit(height, W, H, smooth)
	height = blurOfKit(height, W, H, smooth)
	return litInk(cover, height, W, H, ink)
}

// puffHeight is how high the ink stands when it is blown up like a
// balloon (Balloon in ~/snoggvev/pute): round over every stroke, with no
// ridge and no flat top, at 0.7 of its full height. web/puff-worker.js
// does the same.
func puffHeight(cover []float64, w, h int,
	balloon func(mask []bool, w, h int) []float64) []float64 {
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

// litInk is the ink as pixels, standing as high as height has it and lit
// from the top left.
func litInk(cover, height []float64, W, H int, ink rl.Color) []color.RGBA {
	at := func(x, y int) float64 {
		x, y = max(0, min(W-1, x)), max(0, min(H-1, y))
		return height[y*W+x]
	}
	lx, ly, lz := -0.45, -0.6, 0.66
	ll := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lx, ly, lz = lx/ll, ly/ll, lz/ll
	hx, hy, hz := lx, ly, lz+1
	hl := math.Sqrt(hx*hx + hy*hy + hz*hz)
	hx, hy, hz = hx/hl, hy/hl, hz/hl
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
	px := look.BlankPixels(W, H, rl.NewColor(ink.R, ink.G, ink.B, 0))
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			i := y*W + x
			if cover[i] <= 0 {
				continue
			}
			col := Light(ink, 0)
			if cover[i] >= 0.5 {
				gx := (at(x+1, y) - at(x-1, y)) / 2
				gy := (at(x, y+1) - at(x, y-1)) / 2
				nx, ny, nz := -gx, -gy, 1.0
				nl := math.Sqrt(nx*nx + ny*ny + nz*nz)
				nx, ny, nz = nx/nl, ny/nl, nz/nl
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

// balloonLift is how high the balloon stands, of its full height (a round
// stroke): a little lower, so the light and the shade stay mild.
const balloonLift = 0.7

// blurOfKit is a box blur of radius r, across and then down, as it was in
// internal/kit: every window is summed afresh.
func blurOfKit(v []float64, w, h, r int) []float64 {
	tmp := make([]float64, len(v))
	out := make([]float64, len(v))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sum, n := 0.0, 0
			for d := -r; d <= r; d++ {
				if xx := x + d; xx >= 0 && xx < w {
					sum += v[y*w+xx]
					n++
				}
			}
			tmp[y*w+x] = sum / float64(n)
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sum, n := 0.0, 0
			for d := -r; d <= r; d++ {
				if yy := y + d; yy >= 0 && yy < h {
					sum += tmp[yy*w+x]
					n++
				}
			}
			out[y*w+x] = sum / float64(n)
		}
	}
	return out
}

// balloonOfKit is balloon as it was in internal/kit.
func balloonOfKit(mask []bool, w, h int) []float64 {
	u := make([]float64, w*h)
	if w > 48 && h > 48 {
		cw, ch := w/2, h/2
		coarse := make([]bool, cw*ch)
		for y := 0; y < ch; y++ {
			for x := 0; x < cw; x++ {
				n := 0
				for _, i := range [4]int{
					2*y*w + 2*x, 2*y*w + 2*x + 1,
					(2*y+1)*w + 2*x, (2*y+1)*w + 2*x + 1,
				} {
					if mask[i] {
						n++
					}
				}
				coarse[y*cw+x] = n >= 2
			}
		}
		cu := balloonOfKit(coarse, cw, ch)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if mask[y*w+x] {
					// u grows with the square of the size
					u[y*w+x] = 4 * cu[min(ch-1, y/2)*cw+
						min(cw-1, x/2)]
				}
			}
		}
	}
	rounds := 40
	if w <= 48 || h <= 48 {
		rounds = 400
	}
	for r := 0; r < rounds; r++ {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				i := y*w + x
				if !mask[i] {
					continue
				}
				var s float64
				if x > 0 {
					s += u[i-1]
				}
				if x < w-1 {
					s += u[i+1]
				}
				if y > 0 {
					s += u[i-w]
				}
				if y < h-1 {
					s += u[i+w]
				}
				u[i] = (s + 1) / 4
			}
		}
	}
	return u
}
