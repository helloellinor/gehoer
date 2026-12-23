package effects

import (
	"fmt"
	"image/color"

	"gehoer/internal/bake"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// struckFonts are the dot font's digits struck into each metal.
var struckFonts = map[material.FaceKind]rl.Font{}

// Struck tells whether the digits are struck into the metal of kind yet.
func Struck(kind material.FaceKind) bool {
	_, ok := struckFonts[kind]
	return ok
}

// digitShapes are the digits of the one digit font, and digitPlace tells
// where they lie in its picture. They are read once: StruckFont is asked
// in every frame, and it takes a while before the metal is ready.
var (
	digitShapes []digitShape
	digitPlace  look.Fingerprint
)

// digitShape is one digit: its place and size in the font's picture, and
// how much of each of its pixels it covers.
type digitShape struct {
	x, y, w, h int
	cover      []float64
}

// readDigits reads digitShapes and digitPlace from the font f. It asks
// raylib, so it runs on the main thread.
func readDigits(f rl.Font) {
	digitPlace = look.NewFingerprint()
	for _, r := range "0123456789" {
		rec := rl.GetGlyphAtlasRec(f, r)
		digitPlace.Nums(int64(rec.X), int64(rec.Y),
			int64(rec.Width), int64(rec.Height))
		img := rl.GetGlyphInfo(f, r).Image
		w, h := int(img.Width), int(img.Height)
		if w == 0 || h == 0 {
			continue
		}
		cols := rl.LoadImageColors(&img)
		cover := make([]float64, w*h)
		for i := range cover {
			cover[i] = float64(cols[i].A) / 255
		}
		rl.UnloadImageColors(cols)
		digitShapes = append(digitShapes,
			digitShape{int(rec.X), int(rec.Y), w, h, cover})
	}
}

// strikeDigits is the font's picture, W × H, with each digit struck into
// metal. No raylib in it: it runs on a thread of its own (bake.Later).
func strikeDigits(metal string, W, H int) []color.RGBA {
	atlas := look.BlankPixels(W, H, rl.Blank)
	for _, d := range digitShapes {
		px := material.Plate(metal, d.w, d.h, 5,
			func(x, y int) float64 { return d.cover[y*d.w+x] })
		for i, c := range px {
			x, y := d.x+i%d.w, d.y+i/d.w
			if x < W && y < H {
				atlas[y*W+x] = c
			}
		}
	}
	return atlas
}

// StruckFont is the digit font f with its digits struck into the metal of
// kind: the same glyphs in the same places, so a number is set as ever.
// f must be the same font every time: what is read from it is kept.
func StruckFont(f rl.Font, kind material.FaceKind) rl.Font {
	if struck, ok := struckFonts[kind]; ok {
		return struck
	}
	if digitPlace == 0 {
		readDigits(f)
	}
	W, H := int(f.Texture.Width), int(f.Texture.Height)
	metal := material.FaceMetals[kind]
	// where the digits lie in the font's picture is part of the name:
	// a baked one fits only a font laid out the same
	name := material.MarkMetal(fmt.Sprintf("digits-%s-%x", metal,
		uint64(digitPlace)))
	atlas := bake.Later(name, W, H, func() []color.RGBA {
		return strikeDigits(metal, W, H)
	})
	if atlas == nil {
		return f // not struck yet: the plain digits meanwhile
	}
	f.Texture = bake.PixelTexture(W, H, atlas)
	rl.GenTextureMipmaps(&f.Texture)
	rl.SetTextureFilter(f.Texture, rl.FilterTrilinear)
	rl.SetTextureWrap(f.Texture, rl.WrapClamp)
	struckFonts[kind] = f
	return f
}
