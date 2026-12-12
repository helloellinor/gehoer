package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"

	"gehoer/pute"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The game's metal: real shapes (a button with a flat top and rounded
// edges, a half ball) under a real metal shader, satin finished. It is
// worked out by pute/metall.go, fetched from ~/snoggvev/pute by
// hent-pute.sh; see there for how the light is reckoned.

// homeMetal is the metal of the name and the gear on the home screen.
var homeMetal = "staal"

// faceMetals are the metals of the score box at ×2, ×3 and ×4, and of
// the medals: bronze, silver, gold.
var faceMetals = []string{"bronse", "sylv", "gull"}

// satinRu is how matt all the game's metal is, 0 a mirror and 1 quite
// matt; pute's own satin is 0.38, and 0.8 was chosen from pictures
// (Sak 153). GEHOER_FRAMLEGG_RU sets it, for such pictures.
var satinRu = func() float64 {
	ru := 0.8
	fmt.Sscan(os.Getenv("GEHOER_FRAMLEGG_RU"), &ru)
	return ru
}()

// metalDeep is how much deeper in colour the score box's and the
// medals' metals are than pute's: each part of the colour raised to
// it, so 1 is as they were. GEHOER_FRAMLEGG_DJUP sets it (Sak 163).
var metalDeep = func() float64 {
	deep := 1.35 // half way from pute's own to 1.7, which was too much
	fmt.Sscan(os.Getenv("GEHOER_FRAMLEGG_DJUP"), &deep)
	return deep
}()

// metalMark names the metal's measures now, for the baked pictures.
func metalMark() string {
	return fmt.Sprintf("m%.0f.%.0f.%.0f", satinRu*100, metalDeep*10,
		pregTone*100)
}

// satinMetal is the satin metal named name, over × over samples a pixel.
func satinMetal(name string, over int) pute.MetallVal {
	m, _ := pute.MetallStandard(name, pute.Satin)
	m.Overs = over
	m.Ru = satinRu
	if name != homeMetal {
		// deeper in colour: matt, gold and bronze were alike
		for i, c := range m.F0 {
			m.F0[i] = math.Pow(c, metalDeep)
		}
	}
	return m
}

// coverImage is a w × h picture whose coverage at (x, y) is at(x, y).
func coverImage(w, h int, at func(x, y int) float64) *image.Alpha {
	img := image.NewAlpha(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetAlpha(x, y, color.Alpha{u8(at(x, y))})
		}
	}
	return img
}

// pixelsOf is img as the pixels of a texture.
func pixelsOf(img *image.NRGBA) []color.RGBA {
	b := img.Bounds()
	px := make([]color.RGBA, b.Dx()*b.Dy())
	for i := range px {
		c := img.NRGBAAt(b.Min.X+i%b.Dx(), b.Min.Y+i/b.Dx())
		px[i] = color.RGBA{c.R, c.G, c.B, c.A}
	}
	return px
}

// satinFace is the face of the score box in its metal: a button, flat on
// top, its edge and corners rounded.
func satinFace(key faceKey) rl.Texture2D {
	w, h := key.w, key.h
	name := fmt.Sprintf("flate-%s-%d", faceMetals[key.kind], key.corner)
	// e: so many pixels of the shape's outermost edge are cut away. An
	// edge stands straight up there, and mirrors white (Fresnel): a
	// light line round the box, strange in the dark theme (Sak 146).
	e := 0
	if framleggFlat != "" {
		e = 3
		name += "-flat"
	}
	px := baked(name, w, h, func() []color.RGBA {
		// a clear pixel all round: the edge is measured from what
		// is clear
		p := e + 1
		mask := coverImage(w+2*p, h+2*p, func(x, y int) float64 {
			if x < 1 || y < 1 || x > w+2*e || y > h+2*e {
				return 0
			}
			return cornerCover(x-1, y-1, w+2*e, h+2*e, key.corner+e)
		})
		m := satinMetal(faceMetals[key.kind], 2).Knapp()
		m.Djupn = knappDjupn // as deep as the buttons (knapp.go)
		if framleggFlat != "" {
			m.Djupn *= knappTryktDjupn
			m.Hoegd = knappTryktHoegd
		}
		img := pute.Metall(mask, m)
		img = img.SubImage(image.Rect(p, p, w+p, h+p)).(*image.NRGBA)
		px := pixelsOf(img)
		for i := range px { // only what the box itself covers
			a := cornerCover(i%w, i/w, w, h, key.corner)
			px[i].A = uint8(float64(px[i].A)*a + 0.5)
		}
		return px
	})
	t := pixelTexture(w, h, px)
	rl.SetTextureFilter(t, rl.FilterBilinear)
	return t
}

// plate is flat satin metal, w × h, seen from straight above, with the
// shape whose coverage is cover struck down into it, deep pixels deep.
// Only the struck shape is kept: the rest is clear, to be laid on a face
// of the same metal.
func plate(name string, w, h int, deep float64,
	cover func(x, y int) float64) []color.RGBA {
	const pad = 4 // the plate's own edge, kept clear of the shape
	whole := coverImage(w+2*pad, h+2*pad,
		func(x, y int) float64 { return 1 })
	m := satinMetal(name, 2)
	m.DjupnPx, m.Kamera = 0.5, 0
	m.Preg = coverImage(w+2*pad, h+2*pad, func(x, y int) float64 {
		if x < pad || y < pad || x >= w+pad || y >= h+pad {
			return 0
		}
		return cover(x-pad, y-pad)
	})
	m.PregDjupn = deep
	img := pute.Metall(whole, m)
	px := make([]color.RGBA, w*h)
	for i := range px {
		c := img.NRGBAAt(i%w+pad, i/w+pad)
		// darkened, as an engraving is blackened to be read
		px[i] = color.RGBA{u8(float64(c.R) / 255 * pregTone),
			u8(float64(c.G) / 255 * pregTone),
			u8(float64(c.B) / 255 * pregTone), u8(cover(i%w, i/w))}
	}
	return px
}

// pregTone is how light what is struck into the metal is against the
// metal round it: 1 as the metal, less is darker; 0.35 so the score
// is read at a glance (Sak 154). GEHOER_FRAMLEGG_PREG sets it, for
// pictures to choose from.
var pregTone = func() float64 {
	tone := 0.35
	fmt.Sscan(os.Getenv("GEHOER_FRAMLEGG_PREG"), &tone)
	return tone
}()

// pregFonts are the dot font's digits struck into each metal.
var pregFonts = map[faceKind]rl.Font{}

// pregFont is the digit font with its digits struck into the metal of
// kind: the same glyphs in the same places, so a number is set as ever.
func (g *Game) pregFont(kind faceKind) rl.Font {
	if f, ok := pregFonts[kind]; ok {
		return f
	}
	f := g.digitFont
	W, H := int(f.Texture.Width), int(f.Texture.Height)
	// where the digits lie in the font's picture is part of the name:
	// a baked one fits only a font laid out the same
	place := avtrykk(14695981039346656037)
	for _, r := range "0123456789" {
		rec := rl.GetGlyphAtlasRec(f, r)
		place.tal(int64(rec.X), int64(rec.Y),
			int64(rec.Width), int64(rec.Height))
	}
	name := fmt.Sprintf("sifre-%s-%x", faceMetals[kind], uint64(place))
	atlas := baked(name, W, H, func() []color.RGBA {
		atlas := blankPixels(W, H, rl.Blank)
		for _, r := range "0123456789" {
			gi := rl.GetGlyphInfo(f, r)
			rec := rl.GetGlyphAtlasRec(f, r)
			w, h := int(gi.Image.Width), int(gi.Image.Height)
			if w == 0 || h == 0 {
				continue
			}
			cols := rl.LoadImageColors(&gi.Image)
			px := plate(faceMetals[kind], w, h, 5,
				func(x, y int) float64 {
					return float64(cols[y*w+x].A) / 255
				})
			rl.UnloadImageColors(cols)
			for i, c := range px {
				x, y := int(rec.X)+i%w, int(rec.Y)+i/w
				if x < W && y < H {
					atlas[y*W+x] = c
				}
			}
		}
		return atlas
	})
	f.Texture = pixelTexture(W, H, atlas)
	rl.GenTextureMipmaps(&f.Texture)
	rl.SetTextureFilter(f.Texture, rl.FilterTrilinear)
	rl.SetTextureWrap(f.Texture, rl.WrapClamp)
	pregFonts[kind] = f
	return f
}

// comboFace is the metal of the score box now, if it is of metal.
func (g *Game) comboFace() (faceKind, bool) {
	c := g.comboTier()
	return faceKind(c - 2), c >= 2 && c <= 4
}

// scoreDigits draws the score: struck into the box when it is of metal
// (struck is true), in ink otherwise.
func (g *Game) scoreDigits(s string, x, y, size float32, ink rl.Color,
	struck bool) {
	kind, metal := g.comboFace()
	if !struck || !metal || g.digitFont.Texture.ID == 0 {
		g.digits(s, x, y, size, ink)
		return
	}
	g.textIn(g.pregFont(kind), s, x, y, size, rl.White)
}

// satinSugar paints a sugar shape in satin metal: a ball as a half
// ball, any other shape flat on top with a rounded edge; or, with
// key.preg, struck down into a plate of the metal.
func satinSugar(key sugarKey) rl.Texture2D {
	const n = sugarPx
	name := avtrykk(14695981039346656037)
	name.tekst(fmt.Sprintf("%+v", key))
	px := baked(fmt.Sprintf("sukker-%x", uint64(name)), n, n,
		func() []color.RGBA { return satinSugarPixels(key) })
	t := pixelTexture(n, n, px)
	rl.GenTextureMipmaps(&t)
	rl.SetTextureFilter(t, rl.FilterTrilinear)
	return t
}

// satinSugarPixels works satinSugar's picture out.
func satinSugarPixels(key sugarKey) []color.RGBA {
	const n = sugarPx
	shape := key
	shape.satin, shape.preg = "", false
	cover := make([]float64, n*n)
	for i := range cover {
		hit := 0
		for s := range 16 { // 4 × 4 samples a pixel
			x := float64(i%n) + (float64(s%4)+0.5)/4
			y := float64(i/n) + (float64(s/4)+0.5)/4
			if inShape(shape, x, y, n, 1) {
				hit++
			}
		}
		cover[i] = float64(hit) / 16
	}
	at := func(x, y int) float64 { return cover[y*n+x] }
	var px []color.RGBA
	if key.preg {
		px = plate(key.satin, n, n, 4, at)
	} else {
		m := satinMetal(key.satin, 4).Halvkule()
		if key.gear || key.note || key.star || key.heart {
			m = m.Knapp()
			m.Djupn = 0.6
		}
		px = pixelsOf(pute.Metall(coverImage(n, n, at), m))
	}
	return px
}

// metalPixels is ink, given as its coverage, w × h, in satin metal: each
// stroke rounded from its edge, depth deep at most, as puffPixels does
// in candy.
func metalPixels(cover []float64, W, H int, depth float64, smooth int,
	name string) []color.RGBA {
	m := satinMetal(name, 1)
	m.DjupnPx, m.Utjamn = depth, float64(smooth)
	img := pute.Metall(coverImage(W, H, func(x, y int) float64 {
		return cover[y*W+x]
	}), m)
	px := pixelsOf(img)
	// the edge: where there is ink but no metal worked out (less than
	// half covered), the metal next to it, as clear as the ink is thin
	for i := range px {
		if cover[i] <= 0 {
			px[i] = color.RGBA{}
			continue
		}
		if px[i].A == 0 {
			px[i] = nearMetal(img, i%W, i/W)
		}
		px[i].A = u8(cover[i])
	}
	return px
}

// nearMetal is the colour of the nearest worked-out pixel round (x, y).
func nearMetal(img *image.NRGBA, x, y int) color.RGBA {
	for r := 1; r <= 2; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				c := img.NRGBAAt(x+dx, y+dy)
				if c.A > 0 {
					return color.RGBA{c.R, c.G, c.B, 0}
				}
			}
		}
	}
	return color.RGBA{}
}
