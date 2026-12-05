// forsyn draws Gehør as a phone shows it, in a hidden window, and saves the
// home screen and the bonus question as PNG files. Build with -tags touch.
// Run from the project folder: go run -tags touch ./cmd/forsyn <out-folder>
package main

import (
	"os"
	"path/filepath"

	"gehoer/game"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	out := os.Args[1]
	// progress and cards go to a folder of their own, never the player's
	home, _ := os.MkdirTemp("", "forsyn")
	defer os.RemoveAll(home)
	os.Setenv("HOME", home)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	w, h := int32(2392/2), int32(1080/2)
	upright := len(os.Args) > 2 && os.Args[2] == "upright"
	if upright {
		w, h = h, w
	}
	rl.InitWindow(w, h, "forsyn")
	// the window is drawn at twice its size on a Retina screen
	game.WindowSize = func() (float32, float32) { return float32(rl.GetRenderWidth()), float32(rl.GetRenderHeight()) }
	defer rl.CloseWindow()
	game.FitScreen()
	// the phone's screen corners: a radius of 100 pixels
	game.ScreenCorner = func() float32 { return 100 }
	// the camera hole of the phone, upright: at the top, left of the middle
	game.Cutout = func() [4]float32 {
		if upright {
			return [4]float32{454, 0, 540, 126}
		}
		return [4]float32{0, 454, 126, 540} // lying with the top to the left
	}
	g := game.New()
	prefix := "liggjande-"
	if upright {
		prefix = "ståande-"
	}
	shoot := func(name string) {
		for i := 0; i < 3; i++ {
			game.FitScreen()
			g.RenderPiano()
			g.Draw()
		}
		img := rl.LoadImageFromScreen()
		rl.ExportImage(*img, filepath.Join(out, prefix+name))
	}
	shoot("heim.png")
	g.PreviewProgram()
	shoot("leksjonar.png")
	g.PreviewBonus()
	shoot("bonus.png")
	g.PreviewWrongKey()
	shoot("feil.png")
}
