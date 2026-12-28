//go:build !tinyweb

package main

import (
	"os"
	"path/filepath"

	"gehoer/internal/localization"
)

// formerOnPhone is the language an earlier version of the Android app
// began in, on a phone with these languages. Until 2026-12-22 a phone in
// English got nynorsk. From then to 2026-12-28 only an app that was new to
// the phone gave it English or French: it left a mark in home, the app's
// own storage. A phone's backup brings older files back with a new app,
// which then had no mark either (Sak 403).
func formerOnPhone(home string, tags []string) *localization.Language {
	l := localization.DeviceLanguage(tags)
	_, err := os.Stat(filepath.Join(home, "asks-for-english"))
	if err == nil || l == localization.Bokmal {
		return l
	}
	return localization.Nynorsk
}
