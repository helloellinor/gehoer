package game

import (
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// RenderFaceSheet paints the game's metal in each look (rows): the score
// box in bronze, silver, gold and diamond, and the medal balls beside,
// into the PNG at path: for choosing one look for all. Run by cmd/chipicons.
func (g *Game) RenderFaceSheet(path string) {
	// a plate is a minor tenth wider than high: 96 × 2^(15/12) = 228
	const bw, bh, gap, label = 228, 96, 30, 190
	rows := len(material.MetalLooks)
	w := int32(label + 4*(bw+gap) + 3*(bh+gap) + gap)
	h := int32(rows*(bh+gap) + gap)
	rt := rl.LoadRenderTexture(w, h)
	rl.BeginTextureMode(rt)
	rl.ClearBackground(look.Background)
	was := material.MetalLook
	round := look.Corners{look.Small, look.Small, look.Small, look.Small}
	for s := range material.MetalLooks {
		material.SetMetalLook(s)
		y := float32(gap + s*(bh+gap))
		g.text(material.MetalLooks[s], 10, y+bh/2-12, 26, look.Ink)
		for k := range 4 {
			x := float32(label + k*(bw+gap))
			r := rl.NewRectangle(x, y, bw, bh)
			fill := material.Hex(0xbfe0f2) // diamond's ice
			note := material.SugarKey{Filled: true, Note: true}
			note.Colour = material.Hex(0x2f6aa8)
			if k < 3 {
				m := material.MetalOf(material.FaceKind(k))
				fill, note.Colour = m[2], m[len(m)-1]
			}
			material.DrawPuffy(r, round, fill, false)
			material.DrawFace(r, r, round, material.FaceKind(k))
			note.Flags = k + 1
			material.DrawSugar(x+40, y+bh/2, 22, note, rl.White)
			g.digits("1240", x+75, y+bh/2-15, 30, look.Ink)
		}
		// the medals: bronze, silver, gold
		for k := range 3 {
			x := float32(label + 4*(bw+gap) + k*(bh+gap))
			drawMedal(x+bh/2, y+bh/2, bh/2*0.8, medalBronze+k)
		}
	}
	material.SetMetalLook(was)
	rl.EndTextureMode()
	img := rl.LoadImageFromTexture(rt.Texture)
	rl.ImageFlipVertical(img)
	rl.ExportImage(*img, path)
	rl.UnloadImage(img)
	rl.UnloadRenderTexture(rt)
}
