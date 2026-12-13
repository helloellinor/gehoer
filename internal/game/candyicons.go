package game

import (
	"fmt"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// RenderSugarIcons paints the glyphs of the game's chips, each as a PNG of
// px pixels square, into dir: the same sugar the game draws, so pages
// outside the game (Gehørsanalyse) show the very same icons. Run by cmd/chipicons.
func (g *Game) RenderSugarIcons(dir string, px int32) error {
	was := darkTheme
	setTheme(false)
	defer setTheme(was)

	s := float32(px)
	r := s * 0.86 / 2 // drawSugar's radius for a glyph that fills the picture
	icons := map[string]func(){
		"stjerne":     func() { drawSugarStar(s/2, s/2, r, true) },
		"stjerne-tom": func() { drawSugarStar(s/2, s/2, r, false) },
		"flamme": func() {
			drawSugar(s/2, s/2, r, sugarKey{c: colFlame, filled: true, flame: true}, rl.White)
			drawSugar(s/2, s/2, r, sugarKey{c: colFlameCore, filled: true, flame: true, core: true}, rl.White)
		},
		"flamme-tom": func() { drawSugar(s/2, s/2, r, sugarKey{c: colFlame, filled: false, flame: true}, rl.White) },
		"note":       func() { drawSugar(s/2, s/2, r, sugarKey{c: colInk, filled: true, note: true, flags: 1}, rl.White) },
		"rett":       func() { drawSugarBall(s/2, s/2, r, colRight, true) },
		"feil":       func() { drawSugarBall(s/2, s/2, r, colWrong, true) },
		"bla":        func() { drawSugarBall(s/2, s/2, r, colBlue, true) },
		"bla-tom":    func() { drawSugarBall(s/2, s/2, r, colBlue, false) },
		"hjarte":     func() { drawSugarHeart(s/2, s/2, r, colWrong, true) },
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
			setTheme(true)
			defer setTheme(false)
			paint()
		}
	}
	// the score's note at each step of the combo: note-1 … note-5
	for c := 1; c <= 5; c++ {
		key := sugarKey{c: comboColour(c, 0), filled: true, note: true}
		key.flags = c - 1
		icons[fmt.Sprintf("note-%d", c)] = func() {
			drawSugar(s/2, s/2, r, key, rl.White)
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
