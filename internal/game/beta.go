package game

import (
	"fmt"
	"image"
	"math"

	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// beta marks the game as not yet finished: a small tag after the name, in
// the staff's ink with letters in the paper's colour,
// on the home screen. Set it to false and the tag is gone; nothing else
// depends on it.
const beta = true

// stage is what the tag says: how far the game has come
const stage = "alfa"

// drawBeta draws the tag after the name drawn at (x, base) in the given
// size: up by the tops of the letters, as an index stands by a word.
func (g *core) drawBeta(x, base, size float32) {
	if !beta || g.logoFont.Texture.ID == 0 || g.clefFont.Texture.ID == 0 {
		return
	}
	p := g.gehorParts(x, base, size, g.logoFont, g.clefFont)
	sp := g.gehorSpace(size)
	ts := look.TextScale()
	text := float32(int(max(11, 1.1*sp/ts)))
	w := g.widthIn(g.buttonFont, stage, text) + 1.2*sp
	h := text*ts + 0.5*sp
	// the letters' top is the staff's top line (base less four spaces)
	r := rl.NewRectangle(p.ink.X+p.ink.Width+0.6*sp, base-4*sp-h/2, w, h)
	if look.Touch && look.Portrait() {
		// upright the stars stand there: as far left of them as the rows
		// stand apart, over the low letters at the end of the name
		info, _ := g.homeColumn()
		r.X = min(r.X, info.X-look.Pad-w)
	}
	// the staff is rubbed out under the tag, so the paper shows through its
	// letters; then the tag: the bubble with the word cut out of it, the
	// whole puffed as the name is
	paper := look.Background
	if look.Touch {
		paper = look.ButtonFill // the phone's top panel
	}
	look.DrawShape(r, look.Corners{h / 2, h / 2, h / 2, h / 2}, paper)
	g.drawCutTag(stage, r, text, sp)
}

// drawCutTag draws a bubble in r with word cut out of it, in size, and
// puffs the whole as the name is (puffPixels, the loading picture's
// measures: a cushion 0.35 of a staff space deep, smoothed over 0.05 of
// one; sp is the staff space). The picture is painted once, four times as
// large as it is drawn, and kept.
func (g *kit) drawCutTag(word string, r rl.Rectangle, size, sp float32) {
	const k = 4
	ts := look.TextScale()
	key := fmt.Sprint("merke:", word, r.Width, r.Height, size, ts, look.InkFill, look.Dark)
	p, ok := puffedCache[key]
	if !ok {
		m := sp * 0.3 // room round the bubble for its edge
		W, H := int((r.Width+2*m)*k), int((r.Height+2*m)*k)
		paint := func(draw func(img *rl.Image)) []float64 {
			img := rl.GenImageColor(W, H, rl.Blank)
			draw(img)
			cover := make([]float64, W*H)
			cols := rl.LoadImageColors(img)
			for i := range cover {
				cover[i] = float64(cols[i].A) / 255
			}
			rl.UnloadImageColors(cols)
			rl.UnloadImage(img)
			return cover
		}
		// the bubble, reckoned here (no image drawing, which the web's
		// bridge has failed at): a pill, its edge soft over one pixel
		bubble := make([]float64, W*H)
		rad := float64(r.Height / 2 * k)
		cy := float64((m + r.Height/2) * k)
		x0, x1 := float64((m+r.Height/2)*k), float64((m+r.Width-r.Height/2)*k)
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				px, py := float64(x)+0.5, float64(y)+0.5
				dx := math.Max(0, math.Max(x0-px, px-x1))
				d := math.Hypot(dx, py-cy) - rad
				bubble[y*W+x] = math.Min(1, math.Max(0, 0.5-d))
			}
		}
		px := size * ts * k
		tw := rl.MeasureTextEx(g.buttonFont, word, px, 0).X
		letters := paint(func(img *rl.Image) {
			at := rl.NewVector2((m+r.Width/2)*k-tw/2, (m+(r.Height-size*ts)/2)*k)
			paintGlyphs(img, g.buttonFont, []rune(word), at, px)
		})
		space := float64(sp * k)
		smooth := max(1, int(math.Round(space/12*0.6)))
		// a satin metal pill, the word struck down into it (Sak 151)
		cov := func(c []float64) *image.Alpha {
			return material.CoverImage(W, H, func(x, y int) float64 {
				return c[y*W+x]
			})
		}
		mv := material.SatinMetal(material.HomeMetal, 1)
		mv.DepthPx, mv.Smoothing = space*0.35, float64(smooth)
		mv.Emboss, mv.EmbossDepth = cov(letters), space*0.25
		img := material.Metal(cov(bubble), mv)
		tex := look.PixelTexture(W, H, material.PixelsOf(img))
		rl.SetTextureFilter(tex, rl.FilterBilinear)
		p = puffed{tex: tex, at: rl.NewRectangle(-m, -m, float32(W)/k, float32(H)/k)}
		puffedCache[key] = p
	}
	rl.DrawTexturePro(p.tex, rl.NewRectangle(0, 0, float32(p.tex.Width), float32(p.tex.Height)),
		rl.NewRectangle(r.X+p.at.X, r.Y+p.at.Y, p.at.Width, p.at.Height), rl.Vector2{}, 0, rl.White)
}
