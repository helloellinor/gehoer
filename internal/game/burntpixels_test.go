package game

// What is burnt into the piano's wood is seen there and nowhere else, its
// glow with it: a frame with words is held pixel by pixel against the same
// one without, in both themes, cold and hot. It needs a window, and TestMain
// makes it.

import (
	"fmt"
	"testing"

	"gehoer/internal/look"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// burntPixelsMade is what TestMain found wrong.
var burntPixelsMade []string

// makeBurntPixels draws the words in one window.
func makeBurntPixels() (found []string) {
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
	now := 10.0
	seconds := look.Seconds
	defer func() { look.Seconds = seconds }()
	look.Seconds = func() float64 { return now }
	FitScreen()
	PreviewGame(g)
	frame := func() *rl.Image {
		g.beforeFrame()
		g.Draw()
		return shot
	}
	for _, c := range []struct {
		name  string
		hot   bool
		after float64
	}{{"as they are written", false, 0.3}, {"cold", false, 0.9},
		{"hot", true, 0.5}} {
		for _, dark = range []bool{false, true} {
			at := fmt.Sprintf("%s, dark %v", c.name, dark)
			g.Voice.Hush()
			g.stage.Reset()
			g.beforeFrame()
			g.Tick()
			bare := frame()
			g.flashWords("Dette går gjeveg!", voice.Style{
				Hot: c.hot, Level: 4}, now-c.after)
			words := frame()
			in, out := changedIn(g, bare, words)
			if in < 400 {
				found = append(found, fmt.Sprintf("%s: only %d "+
					"pixels are burnt", at, in))
			}
			if out > 0 {
				found = append(found, fmt.Sprintf("%s: %d "+
					"pixels are changed outside the wood",
					at, out))
			}
			rl.UnloadImage(bare)
			rl.UnloadImage(words)
		}
	}
	return found
}

// changedIn counts the pixels that differ between two frames, in the wood
// and outside it.
func changedIn(g *Game, a, b *rl.Image) (in, out int) {
	const edge = 1 // pixels: the wood's own edge lies between two
	wood, _ := g.woodNow()
	k := float32(a.Width) / look.ScreenWidth
	left, right := wood.X*k-edge, (wood.X+wood.Width)*k+edge
	top, foot := wood.Y*k-edge, (wood.Y+wood.Height)*k+edge
	for y := range a.Height {
		for x := range a.Width {
			if rl.GetImageColor(*a, x, y) == rl.GetImageColor(*b, x,
				y) {
				continue
			}
			fx, fy := float32(x), float32(y)
			if fx >= left && fx < right && fy >= top && fy < foot {
				in++
			} else {
				out++
			}
		}
	}
	return in, out
}

// TestBurntPixels tells what makeBurntPixels found.
func TestBurntPixels(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the words need a window: " + windowSkip)
	}
	for _, f := range burntPixelsMade {
		t.Error(f)
	}
}
