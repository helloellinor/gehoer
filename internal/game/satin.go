package game

import (
	"fmt"
	"image/color"

	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/menus"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// the medals' text colours follow their chips
func init() {
	for i, name := range material.FaceMetals {
		medalRules[menus.MedalBronze+i].colour =
			material.ChipColour(name)
	}
}

// embossFonts are the dot font's digits struck into each metal.
var embossFonts = map[material.FaceKind]rl.Font{}

// embossFont is the digit font with its digits struck into the metal of
// kind: the same glyphs in the same places, so a number is set as ever.
func (g *core) embossFont(kind material.FaceKind) rl.Font {
	if f, ok := embossFonts[kind]; ok {
		return f
	}
	f := g.DigitFont
	W, H := int(f.Texture.Width), int(f.Texture.Height)
	// where the digits lie in the font's picture is part of the name:
	// a baked one fits only a font laid out the same
	place := look.Fingerprint(14695981039346656037)
	for _, r := range "0123456789" {
		rec := rl.GetGlyphAtlasRec(f, r)
		place.Nums(int64(rec.X), int64(rec.Y),
			int64(rec.Width), int64(rec.Height))
	}
	name := fmt.Sprintf("digits-%s-%x", material.FaceMetals[kind],
		uint64(place))
	// the glyphs' shapes are read here, on the main thread: raylib may
	// be called from nowhere else; the metal is worked out on a thread
	// of its own (bakedLater, Sak 204)
	type glyph struct {
		x, y, w, h int
		alpha      []float64
	}
	var glyphs []glyph
	for _, r := range "0123456789" {
		gi := rl.GetGlyphInfo(f, r)
		rec := rl.GetGlyphAtlasRec(f, r)
		w, h := int(gi.Image.Width), int(gi.Image.Height)
		if w == 0 || h == 0 {
			continue
		}
		cols := rl.LoadImageColors(&gi.Image)
		alpha := make([]float64, w*h)
		for i := range alpha {
			alpha[i] = float64(cols[i].A) / 255
		}
		rl.UnloadImageColors(cols)
		glyphs = append(glyphs,
			glyph{int(rec.X), int(rec.Y), w, h, alpha})
	}
	atlas := look.BakedLater(name, W, H, func() []color.RGBA {
		atlas := look.BlankPixels(W, H, rl.Blank)
		for _, gl := range glyphs {
			px := material.Plate(material.FaceMetals[kind], gl.w, gl.h, 5,
				func(x, y int) float64 {
					return gl.alpha[y*gl.w+x]
				})
			for i, c := range px {
				x, y := gl.x+i%gl.w, gl.y+i/gl.w
				if x < W && y < H {
					atlas[y*W+x] = c
				}
			}
		}
		return atlas
	})
	if atlas == nil {
		return g.DigitFont // not struck yet: the plain digits meanwhile
	}
	f.Texture = look.PixelTexture(W, H, atlas)
	rl.GenTextureMipmaps(&f.Texture)
	rl.SetTextureFilter(f.Texture, rl.FilterTrilinear)
	rl.SetTextureWrap(f.Texture, rl.WrapClamp)
	embossFonts[kind] = f
	return f
}

// comboFace is the metal of the score box now, if it is of metal.
func (g *Game) comboFace() (material.FaceKind, bool) {
	c := g.comboTier()
	return material.FaceKind(c - 2), c >= 2 && c <= 4
}

// scoreDigits draws the score: struck into the box when it is of metal
// (struck is true), in ink otherwise.
func (g *Game) scoreDigits(s string, x, y, size float32, ink rl.Color,
	struck bool) {
	kind, metal := g.comboFace()
	if !struck || !metal || g.DigitFont.Texture.ID == 0 {
		g.Digits(s, x, y, size, ink)
		return
	}
	g.TextIn(g.embossFont(kind), s, x, y, size, rl.White)
}
