package main

import "testing"

// What is typed on an ordinary keyboard gets the spaces French has.
func TestFrenchSpaced(t *testing.T) {
	const s = "\u202f" // the narrow space
	for typed, want := range map[string]string{
		"Prêt ?":          "Prêt" + s + "?",
		"Bravo !":         "Bravo" + s + "!",
		"Lire : do ; ré":  "Lire" + s + ": do" + s + "; ré",
		"« la »":          "«" + s + "la" + s + "»",
		"90 % juste":      "90" + s + "% juste",
		"encore %d fois":  "encore %d fois",
		"d'un ton":        "d’un ton",
		"Bravo" + s + "!": "Bravo" + s + "!",
	} {
		if got := frenchSpaced(typed); got != want {
			t.Errorf("%q: %q, want %q", typed, got, want)
		}
	}
}
