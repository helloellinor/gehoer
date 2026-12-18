package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strconv"

	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The game's metal: real shapes (a button with a flat top and rounded
// edges, a half ball) under a real metal shader, satin finished. It is
// worked out by internal/material/metall.go, fetched from ~/snoggvev/pute by
// fetch-pute.sh; see there for how the light is reckoned.

// homeMetal is the metal of the name and the gear on the home screen.
var homeMetal = "steel"

// faceMetals are the metals of the score box at ×2, ×3 and ×4, and of
// the medals: bronze, silver, gold.
var faceMetals = []string{"bronze", "silver", "gold"}

// satinRoughness is how matt all the game's metal is, 0 a mirror and 1 quite
// matt; pute's own satin is 0.38, and 0.8 was chosen from pictures
// (Sak 153). GEHOER_PROPOSAL_ROUGHNESS sets it, for such pictures.
var satinRoughness = func() float64 {
	return envFloat("GEHOER_PROPOSAL_ROUGHNESS", 0.72) // 10 % shinier than 0.8
}()

// metalDeep is how much deeper in colour the score box's and the
// medals' metals are than pute's: each part of the colour raised to
// it, so 1 is as they were. GEHOER_PROPOSAL_DEPTH sets it (Sak 163).
var metalDeep = func() float64 {
	// half way from pute's own to 1.7, which was too much
	return envFloat("GEHOER_PROPOSAL_DEPTH", 1.35)
}()

func init() { look.BakeMark = metalMark }

// metalMark names the metal's measures now, for the baked pictures.
func metalMark() string {
	// "g": pute's metals at bronze's value, the text follows them, the
	// chips 10 % glossier
	return fmt.Sprintf("m%.0fg.%.0f.%.0f", satinRoughness*100, metalDeep*10,
		embossTone*100)
}

// satinMetal is the satin metal named name, over × over samples a pixel.
func satinMetal(name string, over int) material.MetalParams {
	m, _ := material.MetalDefault(name, material.Satin)
	m.Oversample = over
	m.Roughness = satinRoughness
	if name != homeMetal {
		m.F0 = medalF0(name)
	}
	return m
}

// deepF0 is the metal's F0 made deeper: matt, gold and bronze were
// alike.
func deepF0(name string) (f [3]float64) {
	for i, c := range material.Metals[name] {
		f[i] = math.Pow(c, metalDeep)
	}
	return f
}

// medalF0 is the metal's deeper F0 brought down to bronze's value,
// every part scaled alike so the hue stays.
func medalF0(name string) [3]float64 {
	f := deepF0(name)
	k := min(1, valueOf(deepF0("bronze"))/valueOf(f))
	for i := range f {
		f[i] *= k
	}
	return f
}

// lin is an sRGB channel, 0–1, in linear light; srgb the way back.
func lin(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func srgb(v float64) float64 {
	if v <= 0.0031308 {
		return v * 12.92
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}

// valueOf is a colour's value, as a painter means it: its luminance,
// of linear light.
func valueOf(c [3]float64) float64 {
	return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
}

// plateRoughness is how matt the score box's chips are: 10 % glossier than
// the rest of the metal (2026-12-12).
func plateRoughness() float64 { return satinRoughness * 0.9 }

// chipColour is what a chip of the metal averages to once lit: the
// colour the metal's text is written in.
func chipColour(name string) rl.Color {
	const w, h, corner = 96, 48, 14
	mask := coverImage(w, h, func(x, y int) float64 {
		return cornerCover(x, y, w, h, corner)
	})
	m := satinMetal(name, 1).Button()
	m.Depth, m.Roughness = buttonDepth, plateRoughness()
	c := meanLight(material.Metal(mask, m))
	return rl.NewColor(u8(srgb(c[0])), u8(srgb(c[1])), u8(srgb(c[2])),
		255)
}

// the medals' text colours follow their chips
func init() {
	for i, name := range faceMetals {
		medalRules[medalBronze+i].colour = chipColour(name)
	}
}

// meanLight is the mean colour of img's covered pixels, in linear light,
// each weighed by its cover.
func meanLight(img *image.NRGBA) (c [3]float64) {
	var sum float64
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			p := img.NRGBAAt(x, y)
			a := float64(p.A) / 255
			c[0] += a * lin(float64(p.R)/255)
			c[1] += a * lin(float64(p.G)/255)
			c[2] += a * lin(float64(p.B)/255)
			sum += a
		}
	}
	for i := range c {
		c[i] /= max(sum, 1e-9)
	}
	return c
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
		px[i] = color.RGBA(c)
	}
	return px
}

// satinFace is the face of the score box in its metal: a button, flat on
// top, its edge and corners rounded.
func satinFace(key faceKey) rl.Texture2D {
	w, h := key.w, key.h
	name := fmt.Sprintf("face-%s-%d", faceMetals[key.kind], key.corner)
	// e: so many pixels of the shape's outermost edge are cut away. An
	// edge stands straight up there, and mirrors white (Fresnel): a
	// light line round the box, strange in the dark theme (Sak 146).
	e := 0
	if flatProposal != "" {
		e = 3
		name += "-flat"
	}
	px := look.BakedLater(name, w, h, func() []color.RGBA {
		// a clear pixel all round: the edge is measured from what
		// is clear
		p := e + 1
		mask := coverImage(w+2*p, h+2*p, func(x, y int) float64 {
			if x < 1 || y < 1 || x > w+2*e || y > h+2*e {
				return 0
			}
			return cornerCover(x-1, y-1, w+2*e, h+2*e, key.corner+e)
		})
		m := satinMetal(faceMetals[key.kind], 2).Button()
		m.Roughness = plateRoughness()
		m.Depth = buttonDepth // as deep as the buttons (button.go)
		if flatProposal != "" {
			m.Depth *= pressedDepth
			m.Height = pressedHeight
		}
		img := metalImage(mask, m)
		img = img.SubImage(image.Rect(p, p, w+p, h+p)).(*image.NRGBA)
		px := pixelsOf(img)
		for i := range px { // only what the box itself covers
			a := cornerCover(i%w, i/w, w, h, key.corner)
			px[i].A = uint8(float64(px[i].A)*a + 0.5)
		}
		return px
	})
	if px == nil {
		return rl.Texture2D{} // not done yet (bakedLater)
	}
	t := look.PixelTexture(w, h, px)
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
	m.Roughness = plateRoughness() // struck into a chip: as glossy as it
	m.DepthPx, m.Camera = 0.5, 0
	m.Emboss = coverImage(w+2*pad, h+2*pad, func(x, y int) float64 {
		if x < pad || y < pad || x >= w+pad || y >= h+pad {
			return 0
		}
		return cover(x-pad, y-pad)
	})
	m.EmbossDepth = deep
	img := metalImage(whole, m)
	px := make([]color.RGBA, w*h)
	for i := range px {
		c := img.NRGBAAt(i%w+pad, i/w+pad)
		// darkened, as an engraving is blackened to be read
		px[i] = color.RGBA{u8(float64(c.R) / 255 * embossTone),
			u8(float64(c.G) / 255 * embossTone),
			u8(float64(c.B) / 255 * embossTone), u8(cover(i%w, i/w))}
	}
	return px
}

// embossTone is how light what is struck into the metal is against the
// metal round it: 1 as the metal, less is darker; 0.35 so the score
// is read at a glance (Sak 154). GEHOER_PROPOSAL_EMBOSS sets it, for
// pictures to choose from.
var embossTone = func() float64 {
	return envFloat("GEHOER_PROPOSAL_EMBOSS", 0.35)
}()

// envFloat is the number in the environment variable name, or def. Not
// fmt.Sscan: it reports a blank as a panic it catches again, and
// TinyGo in the browser cannot catch it (Sak 206).
func envFloat(name string, def float64) float64 {
	v, err := strconv.ParseFloat(os.Getenv(name), 64)
	if err != nil {
		return def
	}
	return v
}

// embossFonts are the dot font's digits struck into each metal.
var embossFonts = map[faceKind]rl.Font{}

// embossFont is the digit font with its digits struck into the metal of
// kind: the same glyphs in the same places, so a number is set as ever.
func (g *kit) embossFont(kind faceKind) rl.Font {
	if f, ok := embossFonts[kind]; ok {
		return f
	}
	f := g.digitFont
	W, H := int(f.Texture.Width), int(f.Texture.Height)
	// where the digits lie in the font's picture is part of the name:
	// a baked one fits only a font laid out the same
	place := look.Fingerprint(14695981039346656037)
	for _, r := range "0123456789" {
		rec := rl.GetGlyphAtlasRec(f, r)
		place.Nums(int64(rec.X), int64(rec.Y),
			int64(rec.Width), int64(rec.Height))
	}
	name := fmt.Sprintf("digits-%s-%x", faceMetals[kind], uint64(place))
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
			px := plate(faceMetals[kind], gl.w, gl.h, 5,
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
		return g.digitFont // not struck yet: the plain digits meanwhile
	}
	f.Texture = look.PixelTexture(W, H, atlas)
	rl.GenTextureMipmaps(&f.Texture)
	rl.SetTextureFilter(f.Texture, rl.FilterTrilinear)
	rl.SetTextureWrap(f.Texture, rl.WrapClamp)
	embossFonts[kind] = f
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
	g.textIn(g.embossFont(kind), s, x, y, size, rl.White)
}

// satinSugar paints a sugar shape in satin metal: a ball as a half
// ball, any other shape flat on top with a rounded edge; or, with
// key.preg, struck down into a plate of the metal.
func satinSugar(key sugarKey) rl.Texture2D {
	const n = sugarPx
	name := look.Fingerprint(14695981039346656037)
	name.Text(fmt.Sprintf("%+v", key))
	px := look.BakedLater(fmt.Sprintf("metalcandy-%x", uint64(name)), n, n,
		func() []color.RGBA { return satinSugarPixels(key) })
	if px == nil {
		return rl.Texture2D{} // not done yet (bakedLater)
	}
	t := look.PixelTexture(n, n, px)
	rl.GenTextureMipmaps(&t)
	rl.SetTextureFilter(t, rl.FilterTrilinear)
	return t
}

// satinSugarPixels works satinSugar's picture out.
func satinSugarPixels(key sugarKey) []color.RGBA {
	const n = sugarPx
	shape := key
	shape.satin, shape.emboss = "", false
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
	if key.emboss {
		px = plate(key.satin, n, n, 4, at)
	} else {
		m := satinMetal(key.satin, 4).Hemisphere()
		if key.gear || key.note || key.star || key.heart {
			m = m.Button()
			m.Depth = 0.6
		}
		px = pixelsOf(metalImage(coverImage(n, n, at), m))
	}
	return px
}

// metalPixels is ink, given as its coverage, w × h, in satin metal: each
// stroke rounded from its edge, depth deep at most, as puffPixels does
// in candy.
func metalPixels(cover []float64, W, H int, depth float64, smooth int,
	name string) []color.RGBA {
	m := satinMetal(name, 1)
	m.DepthPx, m.Smoothing = depth, float64(smooth)
	img := metalImage(coverImage(W, H, func(x, y int) float64 {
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
