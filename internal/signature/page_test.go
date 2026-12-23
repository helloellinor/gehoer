package signature

import (
	"testing"

	"gehoer/internal/localization"
)

// What the page asks, sounds and counts is held by TestOwnPages in game,
// which has the window it needs.

// The count of signs on the circle of fifths reads as English does:
// one sharp, three sharps, two flats.
func TestSignsInEnglish(t *testing.T) {
	want := map[int]string{0: "none", 1: "1 sharp", 3: "3 sharps",
		-1: "1 flat", -2: "2 flats", -5: "5 flats"}
	for n, w := range want {
		got := localization.English.Tr(signsLabel(n))
		if got != w {
			t.Errorf("%d signs: %q, want %q", n, got, w)
		}
	}
}
