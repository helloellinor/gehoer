//go:build !tinyweb

package main

import (
	"os"
	"path/filepath"
	"runtime"

	"gehoer/internal/game"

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
		// on failure, as with no bundle: it runs from where it is
		_ = os.Chdir(resources)
	}
}

func main() {
	w, h := prepare()
	rl.SetConfigFlags(rl.FlagMsaa4xHint | rl.FlagVsyncHint)
	rl.InitWindow(w, h, "Gehør")
	game.FitScreen()
	defer rl.CloseWindow()
	// on a phone the screen sets the pace: at 90 or 120 Hz a cap of 60
	// would show the frames unevenly, one refresh and then two, and every
	// movement would stutter
	if runtime.GOOS == "android" {
		rl.SetTargetFPS(0)
	} else {
		rl.SetTargetFPS(60)
	}

	game.Intro = runtime.GOOS == "android" // the loading picture, as on the web page
	g := game.New()
	defer g.Close()
	g.Run()
}
