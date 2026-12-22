package kit

import (
	"gehoer/internal/bake"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The puffy name: the clef and the letters painted into one image, blown
// up like the sugar from the edge of every stroke, and lit by the same
// light from the top left. In black it becomes glossy, like liquorice:
// every stroke gets its own shine along its lit side.

// puffed is a picture painted once and kept, and where it is drawn.
type puffed struct {
	tex rl.Texture2D
	// where the picture lies on the canvas: for the name, reckoned from
	// its (x, baseline); for a tag, from its corner (DrawCutTag); for
	// plain shapes, the place itself (drawPuffed)
	at rl.Rectangle
}

// whole is all of the picture t, as the part of it to draw.
func whole(t rl.Texture2D) rl.Rectangle {
	return rl.NewRectangle(0, 0, float32(t.Width), float32(t.Height))
}

// logoK is how many image pixels the name is painted with per canvas unit:
// as many as the screen shows, so it is drawn pixel for pixel, never
// shrunk through blurred mipmaps (at a fixed 2 it was softer than the rest).
func logoK() float32 {
	scale, _ := look.ViewScale()
	return max(1, scale*look.DrawScale())
}

// puffyLogo gives the puffed name for a size, painting it the first time.
func (g *Kit) puffyLogo(size float32,
	color rl.Color) (rl.Texture2D, rl.Rectangle, bool) {
	if g.LogoBig.Texture.ID == 0 || g.ClefBig.Texture.ID == 0 {
		return rl.Texture2D{}, rl.Rectangle{}, false
	}
	// the colour too: the theme can change it while the game runs
	// painted at twice the screen's pixels, then halved by averaging: as
	// smooth as before, and as sharp as the screen can show
	k := 2 * logoK()
	key := [3]float32{size * k, look.TextScale(),
		float32(uint32(color.R)<<16 | uint32(color.G)<<8 |
			uint32(color.B))}
	if look.Dark {
		key[1] = -key[1] // shaded otherwise in the dark
	}
	if p, ok := g.logoCache[key]; ok {
		return p.tex, p.at, true
	}
	parts := g.GehorParts(0, 0, size*k, g.LogoBig, g.ClefBig)
	// clear room round the ink, wide enough for any font's overhang
	m := float32(int(parts.Ink.Height * 0.15))
	w := int32(parts.Ink.Width + 2*m)
	h := int32(parts.Ink.Height + 2*m)
	dx, dy := m-parts.Ink.X, m-parts.Ink.Y
	W, H := int(w), int(h)
	// the clef and the letters each painted and puffed on their own, with
	// the measures of the web page's loading picture (web/loading.js): a
	// shallow cushion, so each stroke is bevelled to a ridge, 0.35 of a
	// staff space deep for the clef and 0.6 for the letters, smoothed over
	// 0.05 of a space; then the letters laid over the clef
	space := float64(parts.clefSize) / 4.024 / 4
	smooth := max(1, int(math.Round(space/12*0.6)))
	coverOf := func(paint func(img *rl.Image)) []float64 {
		img := rl.GenImageColor(int(w), int(h), rl.Blank)
		paint(img)
		cover := make([]float64, W*H)
		cols := rl.LoadImageColors(img)
		for i := range cover {
			cover[i] = float64(cols[i].A) / 255
		}
		rl.UnloadImageColors(cols)
		rl.UnloadImage(img)
		return cover
	}
	// in satin metal (satin.go); color only names the theme now
	clef := material.MetalPixels(coverOf(func(img *rl.Image) {
		// painted five times, each a little to the side: bolder
		for _, d := range []float32{-parts.bold, -parts.bold / 2, 0,
			parts.bold / 2, parts.bold} {
			at := rl.NewVector2(parts.clef.X+d+dx, parts.clef.Y+dy)
			PaintGlyphs(img, g.ClefBig, []rune{0xE050}, at,
				parts.clefSize)
		}
	}), W, H, space*0.35, smooth, material.HomeMetal)
	px := material.MetalPixels(coverOf(func(img *rl.Image) {
		at := rl.NewVector2(parts.text.X+dx, parts.text.Y+dy)
		PaintGlyphs(img, g.LogoBig, []rune("ehør"), at, parts.textSize)
	}), W, H, space*0.6, smooth, material.HomeMetal)
	for i, c := range px {
		// the letters over the clef, by their coverage
		a := float64(c.A) / 255
		u := clef[i]
		mixc := func(top, under uint8) uint8 {
			return uint8(float64(top)*a +
				float64(under)*(1-a) + 0.5)
		}
		px[i] = RGBA8(mixc(c.R, u.R), mixc(c.G, u.G), mixc(c.B, u.B),
			uint8(math.Min(255,
				float64(c.A)+float64(u.A)*(1-a)+0.5)))
	}
	// where it lies, in canvas units, from the name's (x, baseline)
	at := rl.NewRectangle(-dx/k, -dy/k, float32(W)/k, float32(H)/k)
	px, W, H = halve(px, W, H)
	tex := bake.PixelTexture(W, H, px)
	rl.SetTextureFilter(tex, rl.FilterBilinear) // drawn about pixel for pixel
	rl.SetTextureWrap(tex, rl.WrapClamp)
	p := puffed{tex: tex, at: at}
	if g.logoCache == nil {
		g.logoCache = map[[3]float32]puffed{}
	}
	g.logoCache[key] = p
	return p.tex, p.at, true
}

// halve averages each 2 × 2 block of pixels into one, weighting the colour
// by coverage so the edges do not darken or lighten.
func halve(px []color.RGBA, W, H int) ([]color.RGBA, int, int) {
	w, h := W/2, H/2
	out := make([]color.RGBA, w*h)
	for y := range h {
		for x := range w {
			var r, g, b, a float64
			for _, i := range [4]int{
				(2*y)*W + 2*x, (2*y)*W + 2*x + 1,
				(2*y+1)*W + 2*x, (2*y+1)*W + 2*x + 1,
			} {
				c := px[i]
				ca := float64(c.A)
				r, g, b, a = r+float64(c.R)*ca,
					g+float64(c.G)*ca,
					b+float64(c.B)*ca, a+ca
			}
			if a > 0 {
				out[y*w+x] = RGBA8(uint8(r/a+0.5),
					uint8(g/a+0.5), uint8(b/a+0.5),
					uint8(a/4+0.5))
			}
		}
	}
	return out, w, h
}

// PaintGlyphs draws text into an image from the font's own glyph images,
// placed as raylib places them on the screen, with no line box to cut off
// what reaches below the line (the clef's tail does).
func PaintGlyphs(img *rl.Image, f rl.Font, text []rune, pos rl.Vector2,
	size float32) {
	scale := size / float32(f.BaseSize)
	x := pos.X
	for _, r := range text {
		gi := rl.GetGlyphInfo(f, r)
		gw, gh := float32(gi.Image.Width), float32(gi.Image.Height)
		if gw > 0 && gh > 0 {
			dst := rl.NewRectangle(x+float32(gi.OffsetX)*scale,
				pos.Y+float32(gi.OffsetY)*scale,
				gw*scale, gh*scale)
			rl.ImageDraw(img, &gi.Image,
				rl.NewRectangle(0, 0, gw, gh), dst, rl.White)
		}
		x += float32(gi.AdvanceX) * scale
	}
}

// blur is a box blur of radius r, across and then down.
func blur(v []float64, w, h, r int) []float64 {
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

// PuffPixels blows up ink, given as its coverage, w × h, like the sugar:
// a round cushion over each stroke, as high as the stroke is wide (depth
// is not used), lit from the top left. In black it becomes glossy, like
// liquorice: every stroke gets its own shine along its lit side; the dark
// theme's grey is shaded both ways, as the sugar is.
func PuffPixels(cover []float64, W, H int, depth float64, smooth int,
	ink rl.Color) []color.RGBA {
	n := W * H
	mask := make([]bool, n)
	for i, c := range cover {
		mask[i] = c >= 0.5
	}
	// blown up like a balloon (Balloon in ~/snoggvev/pute): round over
	// every stroke, with no ridge and no flat top, at 0.7 of its full
	// height. depth no longer shapes it: a balloon is as high as the stroke
	// is wide. web/puff-worker.js does the same, so the web page's
	// loading picture and the game look alike.
	_ = depth
	u := balloon(mask, W, H)
	height := make([]float64, n)
	for i, v := range u {
		if mask[i] {
			height[i] = 2 * math.Sqrt(v) * balloonLift
		}
	}
	// smoothed a little, so the light runs evenly along each stroke
	height = blur(height, W, H, smooth)
	height = blur(height, W, H, smooth)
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
		material.Light(ink, 0), material.Light(ink, 0.04),
		material.Light(ink, 0.16), material.Light(ink, 0.34),
	}
	if lum := 0.2126*float64(ink.R) + 0.7152*float64(ink.G) +
		0.0722*float64(ink.B); lum >= 100 {
		shades = [][3]float64{
			material.Dark(ink, 0.42), material.Dark(ink, 0.12),
			material.Light(ink, 0), material.Light(ink, 0.3),
		}
	}
	px := look.BlankPixels(W, H, rl.NewColor(ink.R, ink.G, ink.B, 0))
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			i := y*W + x
			if cover[i] <= 0 {
				continue
			}
			col := material.Light(ink, 0)
			if mask[i] {
				gx := (at(x+1, y) - at(x-1, y)) / 2
				gy := (at(x, y+1) - at(x, y-1)) / 2
				nx, ny, nz := -gx, -gy, 1.0
				nl := math.Sqrt(nx*nx + ny*ny + nz*nz)
				nx, ny, nz = nx/nl, ny/nl, nz/nl
				diffuse := math.Max(0, nx*lx+ny*ly+nz*lz)
				spec := math.Pow(math.Max(0, nx*hx+ny*hy+nz*hz), 50)
				col = material.Ramp(shades,
					[]float64{0, 0.35, 0.75, 1}, diffuse)
				back := math.Max(0, ny) * (1 - nz) * 0.18
				for c := range col {
					col[c] += (1 - col[c]) * (spec*0.8 + back)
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

// RGBA8 is a pixel of a painted picture.
func RGBA8(r, g, b, a uint8) color.RGBA { return color.RGBA{r, g, b, a} }

// balloonLift is how high the balloon stands, of its full height (a round
// stroke): a little lower, so the light and the shade stay mild.
const balloonLift = 0.7

// balloon solves ∇²u = −1 inside the mask, u = 0 outside it (the shape
// blown up like a balloon; 2√u is the height), by Gauss–Seidel, starting
// from the answer on a grid half as fine. As pute.go in ~/snoggvev/pute
// and balloon in web/puff-worker.js.
func balloon(mask []bool, w, h int) []float64 {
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
		cu := balloon(coarse, cw, ch)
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
