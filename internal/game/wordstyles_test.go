package game

// A flashing word is outlined, or stands on a plate (effects.FlashStyle).
// This check draws one in both styles and both themes and counts pixels,
// so that the plate, which nothing uses yet, still works the day it is
// switched on. It needs a window, and TestMain makes it.

import (
	"fmt"
	"testing"

	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// wordStylesMade is what TestMain found wrong.
var wordStylesMade []string

// makeWordStyles runs the check in one window.
func makeWordStyles() (found []string) {
	dark := false
	var shot *rl.Image
	p := new(fakePlatform).Platform()
	p.DarkMode = func() bool { return dark }
	p.AfterDraw = func() { shot = rl.LoadImageFromScreen() }
	g, done, fault := hiddenGame(p)
	defer done()
	defer look.SetTheme(false)
	if fault != "" {
		return []string{fault}
	}
	style := effects.FlashStyle
	defer func() { effects.FlashStyle = style }()
	if style != effects.Outlined {
		found = append(found, "the flashing words are not outlined")
	}
	FitScreen()
	PreviewGame(g)
	g.Tick() // the words are placed by the title and the staff

	// flash draws «Stjerne!» in style s, and counts the pixels where it
	// stands that are gold, and those that are ink
	flash := func(s effects.WordStyle, ink rl.Color) (gold, inked int) {
		effects.FlashStyle = s
		g.stage.Popups = nil
		g.flashWords("Stjerne!", voice.Style{Color: look.Star,
			Size: 40}, look.Seconds()-1)
		// so small as they are by a question, few pixels are of one
		// colour
		g.stage.Popups[0].Size = 40
		g.stage.Hold(20) // it does not fade meanwhile
		g.Draw()
		defer rl.UnloadImage(shot)
		scale := float32(shot.Width) / look.ScreenWidth
		x, _, w := g.flashSpot()
		y := g.stage.Popups[0].Y
		h := g.CapHeight(g.TitleFont, g.stage.Popups[0].Size)
		left, right := int32(x*scale), int32((x+w)*scale)
		for py := int32(y * scale); py < int32((y+h)*scale); py++ {
			for px := left; px < right; px++ {
				c := rl.GetImageColor(*shot, px, py)
				if nearly(c, look.Star) {
					gold++
				}
				if nearly(c, ink) {
					inked++
				}
			}
		}
		return gold, inked
	}
	for _, dark = range []bool{false, true} {
		look.FollowTheme()
		gold, edge := flash(effects.Outlined, look.Ink)
		plate, text := flash(effects.Plated, look.OnStar)
		if gold < 100 || edge < 50 {
			found = append(found, fmt.Sprintf("dark %v, outlined: "+
				"%d gold and %d ink", dark, gold, edge))
		}
		if plate < gold || text < 100 {
			found = append(found, fmt.Sprintf("dark %v, plated: "+
				"%d gold, %d outlined, and %d text",
				dark, plate, gold, text))
		}
	}
	return found
}

// nearly reports whether two colours are the same but for a rounding.
func nearly(a, b rl.Color) bool {
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 6 }
	return near(a.R, b.R) && near(a.G, b.G) && near(a.B, b.B)
}

// TestWordStyles tells what makeWordStyles found.
func TestWordStyles(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the words need a window: " + windowSkip)
	}
	for _, w := range wordStylesMade {
		t.Error(w)
	}
}
