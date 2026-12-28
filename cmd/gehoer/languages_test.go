//go:build !android && !tinyweb

package main

import (
	"slices"
	"testing"

	"gehoer/internal/localization"
)

// The Mac's list is read in its order.
func TestAppleLanguages(t *testing.T) {
	for list, want := range map[string][]string{
		"(\n    \"fr-FR\",\n    \"en-GB\"\n)\n": {"fr-FR", "en-GB"},
		"(\n    fr\n)\n":                        {"fr"},
		"":                                      nil,
	} {
		if got := appleLanguages(list); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", list, got, want)
		}
	}
}

// Who has played on the Mac before had French on a French one, else
// nynorsk.
func TestFormerLanguage(t *testing.T) {
	for tag, want := range map[string]*localization.Language{
		"fr-CA": localization.French, "en-GB": localization.Nynorsk,
		"nb-NO": localization.Nynorsk, "de-DE": localization.Nynorsk,
	} {
		if got := formerLanguage([]string{tag}); got != want {
			t.Errorf("%s: %s, want %s", tag, got.Name, want.Name)
		}
	}
}
