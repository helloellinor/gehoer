// Package dev holds the developer tools that draw with the game: the
// layout tool's panel (panel.go), the app's icon (icon.go), the chips'
// icons (candyicons.go) and the sheet of metal looks (metalface.go). Only
// the commands in cmd/ use it (layouttool, icon, chipicons); the app
// never does.
//
// dev sits above internal/game: it may import the game, and the game
// never imports dev. Where the tools need something of the game's own,
// the game opens the smallest door it can (game.Nudges, game.Typing,
// game.DrawMedal and the like), and the rest comes in as values.
package dev

import (
	"gehoer/internal/bake"
	"gehoer/internal/game"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// RenderIcon paints the app's icon, 1024 pixels square, into path: the G
// clef of the name, puffed like it, sitting on a puffed staff, on paper, in
// the rounded square of the Mac's icon grid (824 of 1024, radius 185). The
// same picture serves the Mac, Android and the web. Run by cmd/icon.
//
// It works in coverage: the staff and the clef are each painted white
// into a blank picture, their alpha read back as how much of each pixel
// they cover, and puffed (material.PuffPixels). The layers are then laid
// over one another pixel by pixel, and cut to the rounded square.
func RenderIcon(g *game.Game, path string) {
	const S, pad, radius = 1024, 100, 185
	was := look.Dark
	// the icon is paper and black ink, whatever the screen
	look.SetTheme(false)
	defer look.SetTheme(was)

	space := float32(74) // one staff space
	bottom := float32(S/2) + 2*space
	thick := space * 0.16

	// coverage of what is painted into a blank picture
	coverOf := func(paint func(img *rl.Image)) []float64 {
		img := rl.GenImageColor(S, S, rl.Blank)
		paint(img)
		cover := make([]float64, S*S)
		cols := rl.LoadImageColors(img)
		for i := range cover {
			cover[i] = float64(cols[i].A) / 255
		}
		rl.UnloadImageColors(cols)
		rl.UnloadImage(img)
		return cover
	}
	smooth := max(1, int(math.Round(float64(space)/12*0.6)))
	staff := material.PuffPixels(coverOf(func(img *rl.Image) {
		for i := 0; i < 5; i++ {
			y := bottom - float32(i)*space
			line := rl.NewRectangle(pad, y-thick/2, S-2*pad, thick)
			rl.ImageDrawRectangleRec(img, line, rl.White)
		}
	}), S, S, float64(space)*0.35, smooth, look.Ink)

	// the clef: SMuFL's em is four staff spaces; raylib's size is the line
	// height, 4.024 em (as in GehorParts), drawn a little bold as in the
	// name
	cf := g.ClefBig
	fs := 4 * space * 4.024
	scale := fs / float32(cf.BaseSize)
	gi := rl.GetGlyphInfo(cf, 0xE050)
	w := rl.GetGlyphAtlasRec(cf, 0xE050).Width * scale
	x := float32(S)/2 - w/2 - float32(gi.OffsetX)*scale
	gLine := bottom - space
	bold := space * 0.07
	strokes := []float32{-bold, -bold / 2, 0, bold / 2, bold}
	clef := material.PuffPixels(coverOf(func(img *rl.Image) {
		for _, d := range strokes {
			at := rl.NewVector2(x+d, gLine-fs/2)
			kit.PaintGlyphs(img, cf, []rune{0xE050}, at, fs)
		}
	}), S, S, float64(space)*0.35, smooth, look.Ink)

	// paper in the rounded square, the staff on it, the clef over that
	paper := look.Background
	px := make([]color.RGBA, S*S)
	// coverage of the rounded square at a pixel
	inside := func(x, y float64) float64 {
		cx := math.Max(pad+radius, math.Min(S-pad-radius, x))
		cy := math.Max(pad+radius, math.Min(S-pad-radius, y))
		d := math.Hypot(x-cx, y-cy) - radius
		return math.Max(0, math.Min(1, 0.5-d))
	}
	// top laid over under, by top's alpha ("over" in Porter and Duff)
	over := func(top, under color.RGBA) color.RGBA {
		a := float64(top.A) / 255
		m := func(t, u uint8) uint8 {
			return uint8(float64(t)*a + float64(u)*(1-a) + 0.5)
		}
		alpha := float64(top.A) + float64(under.A)*(1-a) + 0.5
		return color.RGBA{
			m(top.R, under.R), m(top.G, under.G), m(top.B, under.B),
			uint8(math.Min(255, alpha)),
		}
	}
	for y := 0; y < S; y++ {
		for x := 0; x < S; x++ {
			i := y*S + x
			k := inside(float64(x)+0.5, float64(y)+0.5)
			if k <= 0 {
				continue
			}
			bg := color.RGBA{paper.R, paper.G, paper.B, 255}
			c := over(clef[i], over(staff[i], bg))
			c.A = uint8(float64(c.A) * k)
			px[i] = c
		}
	}
	img := rl.GenImageColor(S, S, rl.Blank)
	t := bake.PixelTexture(S, S, px)
	rl.UnloadImage(img)
	out := rl.LoadImageFromTexture(t)
	rl.ExportImage(*out, path)
	rl.UnloadImage(out)
	rl.UnloadTexture(t)
}
