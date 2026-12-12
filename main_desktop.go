//go:build !android && !js

package main

import (
	"os/exec"
	"strings"
	"sync/atomic"
	"time"

	"gehoer/game"
)

func prepare() (width, height int32) {
	useBundleResources()
	followSystemTheme()
	watchForUpdates()
	return int32(game.ScreenWidth), int32(game.ScreenHeight)
}

// followSystemTheme lets the game follow the Mac's light or dark look. The
// Mac keeps it as a setting that is there only when dark; it is read every
// few seconds, off the drawing, so a change in System Settings comes
// through while the game is open.
func followSystemTheme() {
	var isDark atomic.Bool
	read := func() {
		out, err := exec.Command("defaults", "read", "-g", "AppleInterfaceStyle").Output()
		isDark.Store(err == nil && strings.TrimSpace(string(out)) == "Dark")
	}
	read()
	go func() {
		for range time.Tick(2 * time.Second) {
			read()
		}
	}()
	game.DarkMode = isDark.Load
}
