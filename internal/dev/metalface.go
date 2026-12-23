package dev

import (
	"gehoer/internal/game"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// RenderFaceSheet paints the game's metal side by side into the PNG at
// path: the score box in bronze, silver, gold and diamond, then the
// three medals. Run by cmd/chipicons.
//
// The sheet is drawn into a render texture, read back and flipped, as
// OpenGL counts rows from the bottom.
func RenderFaceSheet(g *game.Game, path string) {
	// a plate is a minor tenth wider than high: 96 × 2^(15/12) = 228
	const bw, bh, gap = 228, 96, 30
	const y = float32(gap)
	rt := rl.LoadRenderTexture(gap+4*(bw+gap)+3*(bh+gap), bh+2*gap)
	rl.BeginTextureMode(rt)
	rl.ClearBackground(look.Background)
	round := look.Corners{look.Small, look.Small, look.Small, look.Small}
	for k := range 4 {
		x := float32(gap + k*(bw+gap))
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
		g.Digits("1240", x+75, y+bh/2-15, 30, look.Ink)
	}
	for k := range 3 { // bronze, silver, gold
		x := float32(gap + 4*(bw+gap) + k*(bh+gap))
		game.DrawMedal(x+bh/2, y+bh/2, bh/2*0.8, k)
	}
	rl.EndTextureMode()
	img := rl.LoadImageFromTexture(rt.Texture)
	rl.ImageFlipVertical(img)
	rl.ExportImage(*img, path)
	rl.UnloadImage(img)
	rl.UnloadRenderTexture(rt)
}
