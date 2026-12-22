//go:build !tinyweb

package main

import (
	"os"
	"path/filepath"
)

// mayBeEnglish tells whether the app on Android may start in English when
// the phone is set to it. Until 2026-12-22 it never did: a phone in English
// got nynorsk. Whoever opened the app before then keeps what they have, till
// they choose a language in the settings; whoever opens it for the first time
// now gets the phone's language, as in the browser.
//
// home is the app's own storage. Each start writes the game's files there
// (prepare), so with them there and no mark, the app was opened by a version
// that did not ask. The mark is set at the first start, so this must be
// called before the files are written.
func mayBeEnglish(home string) bool {
	mark := filepath.Join(home, "asks-for-english")
	if _, err := os.Stat(mark); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(home, "assets")); err == nil {
		return false // opened before
	}
	return os.WriteFile(mark, nil, 0o644) == nil
}
