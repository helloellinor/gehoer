package kit

import (
	"gehoer/internal/bake"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The puffy name: the clef and the letters painted into one image and
// rounded off from the edge of every stroke, in satin metal
// (material.MetalPixels).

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

// homeMetal is ink in the name's satin metal (material.MetalPixels), made
// in the middle of drawing a frame.
//
// In the browser the graphics card lights it, on a picture of its own,
// and raylib comes back from there with no view: it is begun again, or
// the rest of the frame is drawn small in the top left corner.
func homeMetal(cover []float64, w, h int, depth float64,
	smooth int) []color.RGBA {
	px := material.MetalPixels(cover, w, h, depth, smooth,
		material.HomeMetal)
	if material.GpuMetal {
		look.BeginView()
	}
	return px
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
	clef := homeMetal(coverOf(func(img *rl.Image) {
		// painted five times, each a little to the side: bolder
		for _, d := range []float32{-parts.bold, -parts.bold / 2, 0,
			parts.bold / 2, parts.bold} {
			at := rl.NewVector2(parts.clef.X+d+dx, parts.clef.Y+dy)
			PaintGlyphs(img, g.ClefBig, []rune{0xE050}, at,
				parts.clefSize)
		}
	}), W, H, space*0.35, smooth)
	px := homeMetal(coverOf(func(img *rl.Image) {
		at := rl.NewVector2(parts.text.X+dx, parts.text.Y+dy)
		PaintGlyphs(img, g.LogoBig, []rune("ehør"), at, parts.textSize)
	}), W, H, space*0.6, smooth)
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

// RGBA8 is a pixel of a painted picture.
func RGBA8(r, g, b, a uint8) color.RGBA { return color.RGBA{r, g, b, a} }
