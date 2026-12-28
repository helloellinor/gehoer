package kit

import (
	"fmt"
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

// keptPictures is how many puffed pictures are kept of each sort. A screen
// draws a few; the rest is room for turning the phone and for changing the
// theme back and forth without painting anew.
const keptPictures = 16

// keep keeps the picture p under key. When there is no more room all the
// old ones are let go first, or a window dragged through many sizes would
// leave one of each on the graphics card.
func keep[K comparable](kept map[K]puffed, key K, p puffed) {
	if len(kept) >= keptPictures {
		// raylib gathers what is drawn and sends it later: what was
		// drawn with the old pictures is sent now, while they are there
		rl.DrawRenderBatchActive()
		for k, old := range kept {
			rl.UnloadTexture(old.tex)
			delete(kept, k)
		}
	}
	kept[key] = p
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
	p := g.NamePicture(size, color).get()
	return p.tex, p.at, true
}

// NamePicture is the puffed name for a size. It needs the name's large
// font and the clef's.
func (g *Kit) NamePicture(size float32, color rl.Color) Picture {
	// painted at twice the screen's pixels, then halved by averaging: as
	// smooth as before, and as sharp as the screen can show
	k := 2 * logoK()
	if g.logoCache == nil {
		g.logoCache = map[string]puffed{}
	}
	// the colour too: the theme can change it while the game runs, and
	// the name is shaded otherwise in the dark
	key := fmt.Sprint("name:", size*k, look.TextScale(), color, look.Dark)
	return Picture{key, g.logoCache, func() func() painted {
		parts := g.GehorParts(0, 0, size*k, g.LogoBig, g.ClefBig)
		letters, clef := g.LogoBig, g.ClefBig
		return func() painted {
			return paintName(parts, letters, clef, k)
		}
	}}
}

// paintName paints the name laid out in parts, k pixels a canvas unit.
func paintName(parts GehorParts, letterFont, clefFont rl.Font,
	k float32) painted {
	// clear room round the ink, wide enough for any font's overhang
	m := float32(int(parts.Ink.Height * 0.15))
	W, H := int(parts.Ink.Width+2*m), int(parts.Ink.Height+2*m)
	dx, dy := m-parts.Ink.X, m-parts.Ink.Y
	// the clef and the letters each painted and puffed on their own, with
	// the measures of the web page's loading picture (web/loading.js): a
	// shallow cushion, so each stroke is bevelled to a ridge, 0.35 of a
	// staff space deep for the clef and 0.6 for the letters, smoothed over
	// 0.05 of a space; then the letters laid over the clef
	space := float64(parts.clefSize) / 4.024 / 4
	smooth := max(1, int(math.Round(space/12*0.6)))
	// in satin metal (satin.go); color only names the theme now
	clef := homeMetal(CoverOf(W, H, func(img *rl.Image) {
		// painted five times, each a little to the side: bolder
		for _, d := range []float32{-parts.bold, -parts.bold / 2, 0,
			parts.bold / 2, parts.bold} {
			at := rl.NewVector2(parts.clef.X+d+dx, parts.clef.Y+dy)
			PaintGlyphs(img, clefFont, []rune{0xE050}, at,
				parts.clefSize)
		}
	}), W, H, space*0.35, smooth)
	px := homeMetal(CoverOf(W, H, func(img *rl.Image) {
		at := rl.NewVector2(parts.text.X+dx, parts.text.Y+dy)
		PaintGlyphs(img, letterFont, []rune("ehør"), at, parts.textSize)
	}), W, H, space*0.6, smooth)
	for i, letter := range px {
		px[i] = Over(letter, clef[i])
	}
	// where it lies, in canvas units, from the name's (x, baseline)
	at := rl.NewRectangle(-dx/k, -dy/k, float32(W)/k, float32(H)/k)
	px, W, H = halve(px, W, H)
	// drawn about pixel for pixel
	return painted{px: px, w: W, h: H, at: at, clamp: true}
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
				out[y*w+x] = color.RGBA{
					R: uint8(r/a + 0.5),
					G: uint8(g/a + 0.5),
					B: uint8(b/a + 0.5),
					A: uint8(a/4 + 0.5),
				}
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
