//go:build !tinyweb

package main

import (
	"os"
	"path/filepath"
	"testing"

	"gehoer/internal/localization"
)

// Who had the Android app before keeps its language: the phone's with the
// mark, and without it bokmål or nynorsk.
func TestFormerOnPhone(t *testing.T) {
	marked, old := t.TempDir(), t.TempDir()
	err := os.WriteFile(filepath.Join(marked, "asks-for-english"), nil,
		0o644)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		home, tag string
		want      *localization.Language
	}{
		{marked, "en-US", localization.English},
		{marked, "fr-CA", localization.French},
		{marked, "nb-NO", localization.Bokmal},
		{old, "en-US", localization.Nynorsk},
		{old, "fr-CA", localization.Nynorsk},
		{old, "nb-NO", localization.Bokmal},
		{old, "de-DE", localization.Nynorsk},
	} {
		got := formerOnPhone(c.home, []string{c.tag})
		if got != c.want {
			t.Errorf("%s, marked %v: %v, want %s", c.tag,
				c.home == marked, got, c.want.Name)
		}
	}
}
