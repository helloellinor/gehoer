package material

import (
	"fmt"
	"gehoer/internal/bake"
	"gehoer/internal/look"
	"image"
	"image/color"
	"math"
	"os"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// HomeMetal is the metal of the name and the gear on the home screen.
var HomeMetal = "steel"

// FaceMetals are the metals of the score box at ×2, ×3 and ×4, and of
// the medals: bronze, silver, gold.
var FaceMetals = []string{"bronze", "silver", "gold"}

// satinRoughness is how matt all the game's metal is, 0 a mirror and 1 quite
// matt; MetalDefault's satin is 0.38, and 0.8 was chosen from pictures
// (Sak 153). GEHOER_PROPOSAL_ROUGHNESS sets it, for such pictures.
var satinRoughness = func() float64 {
	return envFloat("GEHOER_PROPOSAL_ROUGHNESS", 0.72) // 10 % shinier than 0.8
}()

// metalDeep is how much deeper in colour the score box's and the
// medals' metals are than in Metals: each part of the colour raised to
// it, so 1 is as they stand there. GEHOER_PROPOSAL_DEPTH sets it (Sak 163).
var metalDeep = envFloat("GEHOER_PROPOSAL_DEPTH", chosenDeep)

// chosenDeep is half way from 1 to 1.7, which was too much.
const chosenDeep = 1.35

// MarkMetal is the name a picture is baked under: name, and after it the
// metal's measures now. A picture baked with other measures is not this
// one, so a change of metal makes the old files stale (Sak 163). Every
// name given to package bake goes through here, the candy's and the
// buttons' too: without the mark a picture's baked file is not found.
func MarkMetal(name string) string {
	// "g" marks what no number here tells: every metal at bronze's value,
	// the text in its colour, the chips 10 % glossier
	name = fmt.Sprintf("%s-m%.0fg.%.0f.%.0f", name, satinRoughness*100,
		metalDeep*10, embossTone*100)
	return name + unlessChosen("d", metalDeep, chosenDeep)
}

// unlessChosen is what a baked picture's name says of a measure that a
// GEHOER_PROPOSAL variable can set: nothing while it is the chosen one, so
// that what is baked keeps its name, and else mark and the measure, whole.
func unlessChosen(mark string, now, chosen float64) string {
	if now == chosen {
		return ""
	}
	return fmt.Sprintf("-%s%g", mark, now)
}

// SatinMetal is the satin metal named name, over × over samples a pixel.
func SatinMetal(name string, over int) MetalParams {
	m, _ := MetalDefault(name)
	m.Oversample = over
	m.Roughness = satinRoughness
	if name != HomeMetal {
		m.F0 = medalF0(name)
	}
	return m
}

// deepF0 is the metal's F0 made deeper: matt, gold and bronze were
// alike.
func deepF0(name string) (f [3]float64) {
	for i, c := range Metals[name] {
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

// valueOf is a colour's value, as a painter means it: its luminance,
// of linear light.
func valueOf(c [3]float64) float64 {
	return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
}

// plateRoughness is how matt the score box's chips are: 10 % glossier than
// the rest of the metal (2026-12-12).
func plateRoughness() float64 { return satinRoughness * 0.9 }

// ChipColour is what a chip of the metal averages to once lit: the
// colour the metal's text is written in.
func ChipColour(name string) rl.Color {
	const w, h, corner = 96, 48, 14
	mask := CoverImage(w, h, func(x, y int) float64 {
		return cornerCover(x, y, w, h, corner)
	})
	m := SatinMetal(name, 1).Button()
	m.Depth, m.Roughness = buttonDepth, plateRoughness()
	c := meanLight(Metal(mask, m))
	return rl.NewColor(u8(srgb(c[0])), u8(srgb(c[1])), u8(srgb(c[2])),
		255)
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

// CoverImage is a w × h picture whose coverage at (x, y) is at(x, y).
func CoverImage(w, h int, at func(x, y int) float64) *image.Alpha {
	img := image.NewAlpha(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetAlpha(x, y, color.Alpha{u8(at(x, y))})
		}
	}
	return img
}

// PixelsOf is img as the pixels of a texture.
func PixelsOf(img *image.NRGBA) []color.RGBA {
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
	name := fmt.Sprintf("face-%s-%d-flat", FaceMetals[key.kind],
		key.corner)
	// e: so many pixels of the shape's outermost edge are cut away. An
	// edge stands straight up there, and mirrors white (Fresnel): a
	// light line round the box, strange in the dark theme (Sak 146).
	const e = 3
	px := bake.Later(MarkMetal(name), w, h, func() []color.RGBA {
		// a clear pixel all round: the edge is measured from what
		// is clear
		p := e + 1
		mask := CoverImage(w+2*p, h+2*p, func(x, y int) float64 {
			if x < 1 || y < 1 || x > w+2*e || y > h+2*e {
				return 0
			}
			return cornerCover(x-1, y-1, w+2*e, h+2*e, key.corner+e)
		})
		m := SatinMetal(FaceMetals[key.kind], 2).Button()
		m.Roughness = plateRoughness()
		// as deep and as flat as the buttons (button.go)
		m.Depth = buttonDepth
		m.Depth *= flatDepth
		m.Height = flatHeight
		img := metalImage(mask, m)
		img = img.SubImage(image.Rect(p, p, w+p, h+p)).(*image.NRGBA)
		px := PixelsOf(img)
		for i := range px { // only what the box itself covers
			a := cornerCover(i%w, i/w, w, h, key.corner)
			px[i].A = uint8(float64(px[i].A)*a + 0.5)
		}
		return px
	})
	if px == nil {
		return rl.Texture2D{} // not done yet (bake.Later)
	}
	t := bake.PixelTexture(w, h, px)
	rl.SetTextureFilter(t, rl.FilterBilinear)
	return t
}

// Plate is flat satin metal, w × h, seen from straight above, with the
// shape whose coverage is cover struck down into it, deep pixels deep.
// Only the struck shape is kept: the rest is clear, to be laid on a face
// of the same metal.
func Plate(name string, w, h int, deep float64,
	cover func(x, y int) float64) []color.RGBA {
	const pad = 4 // the plate's own edge, kept clear of the shape
	whole := CoverImage(w+2*pad, h+2*pad,
		func(x, y int) float64 { return 1 })
	m := SatinMetal(name, 2)
	m.Roughness = plateRoughness() // struck into a chip: as glossy as it
	m.DepthPx, m.Camera = 0.5, 0
	m.Emboss = CoverImage(w+2*pad, h+2*pad, func(x, y int) float64 {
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

// satinSugar paints a sugar shape in satin metal: a ball as a half
// ball, any other shape flat on top with a rounded edge; or, with
// key.Emboss, struck down into a plate of the metal.
func satinSugar(key SugarKey) rl.Texture2D {
	const n = sugarPx
	px := satinSugarPicture(key)
	if px == nil {
		return rl.Texture2D{} // not done yet (bake.Later)
	}
	t := bake.PixelTexture(n, n, px)
	rl.GenTextureMipmaps(&t)
	rl.SetTextureFilter(t, rl.FilterTrilinear)
	return t
}

// satinSugarPicture is satinSugar's picture, baked or worked out, or nil
// while it is not done. The clear is coloured here and not before it is
// baked: a baked file holds only the part that is not clear.
func satinSugarPicture(key SugarKey) []color.RGBA {
	const n = sugarPx
	name := look.NewFingerprint()
	name.Text(key.bakeName())
	px := bake.Later(MarkMetal(fmt.Sprintf("metalcandy-%x", uint64(name))),
		n, n, func() []color.RGBA { return satinSugarPixels(key) })
	if px != nil {
		colourTheClear(px, n)
	}
	return px
}

// colourTheClear gives each clear pixel of px, w wide, the colour of the
// nearest that is not, and leaves it clear. Drawn small, a picture is read
// from a smaller copy, where each pixel is the mean of several: black among
// them, clear or not, darkens the edge. It works outwards from the shape,
// a ring at a time.
func colourTheClear(px []color.RGBA, w int) {
	done, ring := make([]bool, len(px)), []int(nil)
	for i, c := range px {
		if c.A > 0 {
			done[i] = true
			ring = append(ring, i)
		}
	}
	for len(ring) > 0 {
		var next []int
		reach := func(from, to int) {
			if done[to] {
				return
			}
			c := px[from]
			px[to] = color.RGBA{c.R, c.G, c.B, 0}
			done[to] = true
			next = append(next, to)
		}
		for _, i := range ring {
			if i%w > 0 {
				reach(i, i-1)
			}
			if i%w < w-1 {
				reach(i, i+1)
			}
			if i >= w {
				reach(i, i-w)
			}
			if i+w < len(px) {
				reach(i, i+w)
			}
		}
		ring = next
	}
}

// satinSugarPixels works satinSugar's picture out.
func satinSugarPixels(key SugarKey) []color.RGBA {
	const n = sugarPx
	shape := key
	shape.Satin, shape.Emboss = "", false
	cover := make([]float64, n*n)
	for i := range cover {
		hit := 0
		for s := range 16 { // 4 × 4 samples a pixel
			x := float64(i%n) + (float64(s%4)+0.5)/4
			y := float64(i/n) + (float64(s/4)+0.5)/4
			if InShape(shape, x, y, n, 1) {
				hit++
			}
		}
		cover[i] = float64(hit) / 16
	}
	at := func(x, y int) float64 { return cover[y*n+x] }
	var px []color.RGBA
	if key.Emboss {
		px = Plate(key.Satin, n, n, 4, at)
	} else {
		m := SatinMetal(key.Satin, 4).Hemisphere()
		if key.Gear || key.Note || key.Star || key.Heart {
			m = m.Button()
			m.Depth = 0.6
		}
		px = PixelsOf(metalImage(CoverImage(n, n, at), m))
	}
	return px
}

// MetalPixels is ink, given as its coverage, w × h, in satin metal: each
// stroke rounded from its edge, depth deep at most, and smoothed over
// smooth pixels. PuffPixels does it in candy.
func MetalPixels(cover []float64, W, H int, depth float64, smooth int,
	name string) []color.RGBA {
	m := SatinMetal(name, 1)
	m.DepthPx, m.Smoothing = depth, float64(smooth)
	img := metalImage(CoverImage(W, H, func(x, y int) float64 {
		return cover[y*W+x]
	}), m)
	px := PixelsOf(img)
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
