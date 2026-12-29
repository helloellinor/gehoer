//go:build !android && !tinyweb

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"

	"gehoer/internal/game"
	"gehoer/internal/localization"
	"gehoer/internal/look"
)

func prepare() (width, height int32, p game.Platform) {
	useBundleResources()
	p.DarkMode = followSystemTheme()
	p.UTCOffset = utcOffset
	p.Languages = macLanguages
	p.FormerLanguage = formerLanguage
	watchForUpdates(&p)
	timePresses(&p)
	keepResults(&p)
	giveAccounts(&p)
	p.Basso = func() { // the Mac's «no», for a key nothing takes
		const basso = "/System/Library/Sounds/Basso.aiff"
		// waited for, so it leaves no zombie; no sound is no harm
		go func() { _ = exec.Command("afplay", basso).Run() }()
	}
	return int32(look.ScreenWidth), int32(look.ScreenHeight), p
}

// noFiles: a computer reads the files from the folder they came in.
func noFiles(game.Platform) bool { return false }

// noPicture: a computer that gives no window has a terminal to say it in.
func noPicture(game.Platform, bool) {
	fmt.Fprintln(os.Stderr, "gehoer: no window to draw in")
	os.Exit(1)
}

// pictureLost: a computer's window does not lose its picture.
func pictureLost() bool { return false }

// macLanguages are the Mac's, in the person's own order.
func macLanguages() []string {
	out, err := exec.Command("defaults", "read", "-g",
		"AppleLanguages").Output()
	if err != nil {
		return nil
	}
	return appleLanguages(string(out))
}

// appleLanguages reads the Mac's list, «( "fr-FR", "en-GB" )», with a
// line for each.
func appleLanguages(list string) []string {
	return strings.FieldsFunc(list, func(r rune) bool {
		return strings.ContainsRune("()\", \n", r)
	})
}

// formerLanguage: until 2026-12-28 the Mac was asked for French only, and
// the game began in nynorsk with any other.
func formerLanguage(tags []string) *localization.Language {
	l := localization.DeviceLanguage(tags)
	if l != localization.French {
		return localization.Nynorsk
	}
	return l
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
