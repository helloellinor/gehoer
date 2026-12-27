package voice

import (
	"strings"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/praise"
)

// Every way of every line has French, also as it leads into a name: which
// of them is said is left to chance, so playing the game may miss one.
func TestEveryWayHasFrench(t *testing.T) {
	drill.BuildShapes()
	fr := localization.French
	localization.OnMissedFrench(func(s string) {
		t.Errorf("no French: %q", s)
	})
	defer localization.OnMissedFrench(nil)
	for _, text := range Texts(fr, praise.RankNames, nil) {
		if strings.HasPrefix(text, "rim ") ||
			strings.HasPrefix(text, "fall2 ") {
			continue // Norwegian only; and heard, never shown
		}
		for _, way := range SpokenOf(text, praise.RankNames) {
			said(fr, text, way)
			shown(fr, text, way)
		}
	}
}
