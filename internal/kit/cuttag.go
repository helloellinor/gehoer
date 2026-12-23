package kit

import (
	"fmt"
	"image"
	"math"

	"gehoer/internal/bake"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// DrawCutTag draws a bubble of satin metal in r with word, in size, struck
// down into it (material.Metal). Its edge is rounded off over 0.35 of a
// staff space and smoothed over 0.05 of one, as the name's clef is
// (puffyLogo), and the word lies 0.25 deep; sp is the staff space. The
// picture is painted once, four times as
// large as it is drawn, and kept.
func (g *Kit) DrawCutTag(word string, r rl.Rectangle, size, sp float32) {
	const k = 4
	ts := look.TextScale()
	key := fmt.Sprint("merke:", word, r.Width, r.Height, size, ts,
		look.InkFill, look.Dark)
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
		tw := rl.MeasureTextEx(g.ButtonFont, word, px, 0).X
		letters := paint(func(img *rl.Image) {
			at := rl.NewVector2((m+r.Width/2)*k-tw/2,
				(m+(r.Height-size*ts)/2)*k)
			PaintGlyphs(img, g.ButtonFont, []rune(word), at, px)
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
		tex := bake.PixelTexture(W, H, material.PixelsOf(img))
		rl.SetTextureFilter(tex, rl.FilterBilinear)
		// the picture begins m outside the bubble's corner, and is
		// drawn k times smaller than it is painted
		at := rl.NewRectangle(-m, -m, float32(W)/k, float32(H)/k)
		p = puffed{tex: tex, at: at}
		puffedCache[key] = p
	}
	to := rl.NewRectangle(r.X+p.at.X, r.Y+p.at.Y, p.at.Width, p.at.Height)
	rl.DrawTexturePro(p.tex, whole(p.tex), to, rl.Vector2{}, 0, rl.White)
}
