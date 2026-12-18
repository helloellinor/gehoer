package game

import (
	"fmt"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// RenderSugarIcons paints the glyphs of the game's chips, each as a PNG of
// px pixels square, into dir: the same sugar the game draws, so pages
// outside the game (Gehørsanalyse) show the very same icons. Run by cmd/chipicons.
func (g *Game) RenderSugarIcons(dir string, px int32) error {
	was := look.Dark
	look.SetTheme(false)
	defer look.SetTheme(was)

	s := float32(px)
	r := s * 0.86 / 2 // drawSugar's radius for a glyph that fills the picture
	icons := map[string]func(){
		"stjerne":     func() { material.DrawSugarStar(s/2, s/2, r, true) },
		"stjerne-tom": func() { material.DrawSugarStar(s/2, s/2, r, false) },
		"flamme": func() {
			material.DrawSugar(s/2, s/2, r, material.SugarKey{Colour: colFlame, Filled: true, Flame: true}, rl.White)
			material.DrawSugar(s/2, s/2, r, material.SugarKey{Colour: colFlameCore, Filled: true, Flame: true, Core: true}, rl.White)
		},
		"flamme-tom": func() {
			material.DrawSugar(s/2, s/2, r, material.SugarKey{Colour: colFlame, Filled: false, Flame: true}, rl.White)
		},
		"note": func() {
			material.DrawSugar(s/2, s/2, r, material.SugarKey{Colour: look.Ink, Filled: true, Note: true, Flags: 1}, rl.White)
		},
		"rett":    func() { material.DrawSugarBall(s/2, s/2, r, look.Right, true) },
		"feil":    func() { material.DrawSugarBall(s/2, s/2, r, look.Wrong, true) },
		"bla":     func() { material.DrawSugarBall(s/2, s/2, r, look.Blue, true) },
		"bla-tom": func() { material.DrawSugarBall(s/2, s/2, r, look.Blue, false) },
		"hjarte":  func() { material.DrawSugarHeart(s/2, s/2, r, look.Wrong, true) },
		"kort": func() {
			k := s / 40
			cw, ch := s*0.55, s*0.72
			drawCardStack((s-cw)/2-2.5*k, (s-ch)/2+1.5*k, cw, ch, k)
		},
	}
	// the empty ones have dark glass in the dark theme: those once more, as -natt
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
		key := material.SugarKey{Colour: comboColour(c, 0), Filled: true, Note: true}
		key.Flags = c - 1
		icons[fmt.Sprintf("note-%d", c)] = func() {
			material.DrawSugar(s/2, s/2, r, key, rl.White)
		}
	}
	for name, paint := range icons {
		rt := rl.LoadRenderTexture(px, px)
		rl.BeginTextureMode(rt)
		rl.ClearBackground(rl.Blank)
		paint()
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(rt.Texture)
		rl.ImageFlipVertical(img)
		ok := rl.ExportImage(*img, filepath.Join(dir, name+".png"))
		rl.UnloadImage(img)
		rl.UnloadRenderTexture(rt)
		if !ok {
			return fmt.Errorf("could not write %s", name)
		}
	}
	return nil
}
