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

// Stage is what the tag after the name says: how far the game has come.
// The home screen (menus/beta.go) and the app's loading picture
// (internal/splash) read it here; the web page's loading picture has it
// once more (STAGE in web/loading.js), and a test keeps the two alike.
const Stage = "alfa"

// DrawCutTag draws a bubble of satin metal in r with word, in size, struck
// down into it (material.Metal). Its edge is rounded off over 0.35 of a
// staff space and smoothed over 0.05 of one, as the name's clef is
// (puffyLogo), and the word lies 0.25 deep; sp is the staff space. The
// picture is painted once, four times as large as it is drawn, and kept.
func (g *Kit) DrawCutTag(word string, r rl.Rectangle, size, sp float32) {
	const k = 4
	ts := look.TextScale()
	key := fmt.Sprint("merke:", word, r.Width, r.Height, size, ts,
		look.InkFill, look.Dark)
	p, ok := puffedCache[key]
	if !ok {
		m := sp * 0.3 // room round the bubble for its edge
		W, H := int((r.Width+2*m)*k), int((r.Height+2*m)*k)
		bubble := PillCover(W, H, float64((m+r.Height/2)*k),
			float64((m+r.Width-r.Height/2)*k),
			float64((m+r.Height/2)*k), float64(r.Height/2*k))
		px := size * ts * k
		tw := rl.MeasureTextEx(g.ButtonFont, word, px, 0).X
		letters := CoverOf(W, H, func(img *rl.Image) {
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
		keep(puffedCache, key, p)
	}
	to := rl.NewRectangle(r.X+p.at.X, r.Y+p.at.Y, p.at.Width, p.at.Height)
	rl.DrawTexturePro(p.tex, whole(p.tex), to, rl.Vector2{}, 0, rl.White)
}
