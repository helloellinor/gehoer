package main

import (
	"os"
	"path/filepath"

	"gehoer/game"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// useBundleResources makes the asset paths work when the program runs from
// inside a macOS app bundle (Gehør.app/Contents/MacOS/gehoer), where the
// working directory is not the project folder.
func useBundleResources() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return
	}
	resources := filepath.Join(filepath.Dir(exe), "..", "Resources")
	if _, err := os.Stat(filepath.Join(resources, "assets")); err == nil {
		os.Chdir(resources)
	}
}

func main() {
	w, h := prepare()
	rl.SetConfigFlags(rl.FlagMsaa4xHint | rl.FlagVsyncHint)
	rl.InitWindow(w, h, "Gehør")
	game.FitScreen()
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)

	g := game.New()
	defer g.Close()
	g.Run()
}
