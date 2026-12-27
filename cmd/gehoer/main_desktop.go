//go:build !android && !tinyweb

package main

import (
	"os/exec"
	"strings"
	"sync/atomic"
	"time"

	"gehoer/internal/game"
	"gehoer/internal/look"
)

func prepare() (width, height int32, p game.Platform) {
	useBundleResources()
	p.Intro = true // the loading picture, as on the web page
	p.DarkMode = followSystemTheme()
	p.UTCOffset = utcOffset
	watchForUpdates(&p)
	timePresses(&p)
	p.Basso = func() { // the Mac's «no», for a key nothing takes
		const basso = "/System/Library/Sounds/Basso.aiff"
		// waited for, so it leaves no zombie; no sound is no harm
		go func() { _ = exec.Command("afplay", basso).Run() }()
	}
	return int32(look.ScreenWidth), int32(look.ScreenHeight), p
}

// followSystemTheme lets the game follow the Mac's light or dark look. The
// Mac keeps it as a setting that is there only when dark; it is read every
// few seconds, off the drawing, so a change in System Settings comes
// through while the game is open.
func followSystemTheme() func() bool {
	var isDark atomic.Bool
	read := func() {
		out, err := exec.Command(
			"defaults",
			"read",
			"-g",
			"AppleInterfaceStyle",
		).Output()
		isDark.Store(err == nil &&
			strings.TrimSpace(string(out)) == "Dark")
	}
	read()
	go func() {
		for range time.Tick(2 * time.Second) {
			read()
		}
	}()
	return isDark.Load
}
