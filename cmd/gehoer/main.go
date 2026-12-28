//go:build !tinyweb

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"gehoer/internal/game"
	"gehoer/internal/look"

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
	if took, err := tookSecrets(os.Args); took {
		if err != nil {
			fmt.Fprintln(os.Stderr, "gehoer:", err)
			os.Exit(1)
		}
		return // the app was started for that alone
	}
	w, h, p := prepare()
	if noFiles(p) {
		return
	}
	checking := len(os.Args) > 1 && os.Args[1] == "-check"
	if checking {
		checkStart(&p)
	}
	rl.SetConfigFlags(rl.FlagMsaa4xHint | rl.FlagVsyncHint)
	rl.InitWindow(w, h, "Gehør")
	if !rl.IsWindowReady() {
		noPicture(p, false)
		return
	}
	defer rl.CloseWindow()
	// on a phone the screen sets the pace: at 90 or 120 Hz a cap of 60
	// would show the frames unevenly, one refresh and then two, and every
	// movement would stutter
	if runtime.GOOS == "android" {
		rl.SetTargetFPS(0)
	} else {
		rl.SetTargetFPS(60)
	}

	if checking {
		// before the game is made: not even its loading is heard
		rl.InitAudioDevice()
		rl.SetMasterVolume(0)
	}
	g := game.New(p)
	defer g.Close()
	g.Run()
	if pictureLost() {
		noPicture(p, true)
	}
}

// checkStart makes this a try of whether the game starts (gehoer -check,
// by cmd/try): the window is never shown, no sound is heard, and after a
// second of frames the program ends. It plays with what is saved under
// HOME, so give it a HOME with a copy.
func checkStart(p *game.Platform) {
	if look.DisplayAsleep() {
		fmt.Fprintln(os.Stderr, look.ErrDisplayAsleep)
		os.Exit(1)
	}
	rl.SetConfigFlags(rl.FlagWindowHidden)
	var first time.Time
	p.AfterDraw = func() {
		if first.IsZero() {
			first = time.Now()
		}
		if time.Since(first) > time.Second {
			fmt.Println("gehoer: it starts")
			rl.CloseWindow()
			os.Exit(0)
		}
	}
}
