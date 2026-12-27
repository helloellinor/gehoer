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
	p.DarkMode = followSystemTheme()
	p.UTCOffset = utcOffset
	p.SystemFrench = systemFrench
	watchForUpdates(&p)
	timePresses(&p)
	p.Basso = func() { // the Mac's «no», for a key nothing takes
		const basso = "/System/Library/Sounds/Basso.aiff"
		// waited for, so it leaves no zombie; no sound is no harm
		go func() { _ = exec.Command("afplay", basso).Run() }()
	}
	return int32(look.ScreenWidth), int32(look.ScreenHeight), p
}

// systemFrench reports whether the Mac is set to French before any other
// of the game's languages. For the others it is never asked: there the
// game starts in nynorsk, as it always has on the Mac.
func systemFrench() bool {
	out, err := exec.Command("defaults", "read", "-g",
		"AppleLanguages").Output()
	return err == nil && frenchFirst(string(out))
}

// frenchFirst reports whether French is the first of the game's languages
// in the Mac's list, which reads «( "fr-FR", "en-GB" )», a line for each.
func frenchFirst(list string) bool {
	for _, l := range strings.FieldsFunc(list, func(r rune) bool {
		return strings.ContainsRune("()\", \n", r)
	}) {
		switch l, _, _ = strings.Cut(l, "-"); l {
		case "fr":
			return true
		case "nn", "nb", "no", "en":
			return false
		}
	}
	return false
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
