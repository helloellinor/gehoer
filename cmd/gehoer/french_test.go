//go:build !android && !tinyweb

package main

import "testing"

// The first of the Mac's languages that the game has decides.
func TestFrenchFirst(t *testing.T) {
	for list, want := range map[string]bool{
		"(\n    \"fr-FR\",\n    \"en-GB\"\n)\n": true,
		"(\n    \"en-GB\",\n    \"fr-FR\"\n)\n": false,
		"(\n    \"de-DE\",\n    \"fr-CA\"\n)\n": true,
		"(\n    fr\n)\n":                        true,
		"(\n    \"nn-NO\",\n    \"fr-FR\"\n)\n": false,
		"(\n    \"fy-NL\"\n)\n":                 false,
		"":                                      false,
	} {
		if got := frenchFirst(list); got != want {
			t.Errorf("%q: %v, want %v", list, got, want)
		}
	}
}
