package dev

import (
	"fmt"
	"gehoer/internal/chips"
	"gehoer/internal/game"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// RenderSugarIcons paints the glyphs of the game's chips, each as a PNG of
// px pixels square, into dir: the same sugar the game draws, so pages
// outside the game (Gehørsanalyse) show the very same icons. Run by
// cmd/chipicons.
//
// Each icon is a small function that draws one glyph in the middle of the
// picture. They are all drawn in the light theme, each into its own
// render texture, read back, flipped (OpenGL counts rows from the bottom)
// and written as <name>.png. g is not read: it stands for the game being
// set up (fonts, textures) before anything is painted.
func RenderSugarIcons(g *game.Game, dir string, px int32) error {
	was := look.Dark
	look.SetTheme(false)
	defer look.SetTheme(was)

	s := float32(px)
	// drawSugar's radius for a glyph that fills the picture
	r := s * 0.86 / 2
	flame, core := game.FlameColours()
	// the glyphs, each drawn in the middle
	sugar := func(key material.SugarKey) {
		material.DrawSugar(s/2, s/2, r, key, rl.White)
	}
	ball := func(c rl.Color, filled bool) {
		material.DrawSugarBall(s/2, s/2, r, c, filled)
	}
	star := func(filled bool) {
		material.DrawSugarStar(s/2, s/2, r, filled)
	}
	type key = material.SugarKey
	icons := map[string]func(){
		"stjerne":     func() { star(true) },
		"stjerne-tom": func() { star(false) },
		"flamme": func() {
			sugar(key{Colour: flame, Filled: true, Flame: true})
			sugar(key{
				Colour: core, Filled: true,
				Flame: true, Core: true,
			})
		},
		"flamme-tom": func() {
			sugar(key{Colour: flame, Filled: false, Flame: true})
		},
		"note": func() {
			sugar(key{
				Colour: look.Ink, Filled: true,
				Note: true, Flags: 1,
			})
		},
		"rett":    func() { ball(look.Right, true) },
		"feil":    func() { ball(look.Wrong, true) },
		"bla":     func() { ball(look.Blue, true) },
		"bla-tom": func() { ball(look.Blue, false) },
		"hjarte": func() {
			material.DrawSugarHeart(s/2, s/2, r, look.Wrong, true)
		},
		"kort": func() {
			k := s / 40
			cw, ch := s*0.55, s*0.72
			x, y := (s-cw)/2-2.5*k, (s-ch)/2+1.5*k
			game.DrawCardStack(x, y, cw, ch, k)
		},
	}
	// the empty ones have dark glass in the dark theme: those once
	// more, as -natt
	for _, name := range []string{"stjerne-tom", "flamme-tom", "bla-tom"} {
		paint := icons[name]
		icons[name+"-natt"] = func() {
			look.SetTheme(true)
			defer look.SetTheme(false)
			paint()
		}
	}
	// the score's note at each step of the combo: note-1 … note-5
	for c := 1; c <= 5; c++ {
		colour := chips.ComboColour(c)
		k := key{Colour: colour, Filled: true, Note: true}
		k.Flags = c - 1
		icons[fmt.Sprintf("note-%d", c)] = func() { sugar(k) }
	}
	for name, paint := range icons {
		rt := rl.LoadRenderTexture(px, px)
		rl.BeginTextureMode(rt)
		rl.ClearBackground(rl.Blank)
		paint()
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(rt.Texture)
		rl.ImageFlipVertical(img)
		file := filepath.Join(dir, name+".png")
		ok := rl.ExportImage(*img, file)
		rl.UnloadImage(img)
		rl.UnloadRenderTexture(rt)
		if !ok {
			return fmt.Errorf("could not write %s", name)
		}
	}
	return nil
}
