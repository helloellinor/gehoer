package game

import (
	"fmt"
	"time"

	"testing"

	"gehoer/internal/kit"
	"gehoer/internal/look"
)

var homeAheadFault string // what homeAhead found, run by TestMain

// The start screen's first frame paints none of its puffed pictures: they
// are made while the loading picture shows. Were one asked for by other
// measures there than here, it would be painted in vain, and the first
// frame of the game would be long again (2026-12-28).
func TestHomePaintedAhead(t *testing.T) {
	if windowSkip != "" {
		t.Skip(windowSkip)
	}
	if homeAheadFault != "" {
		t.Error(homeAheadFault)
	}
}

func homeAhead() string {
	g, done, fault := hiddenGame(new(fakePlatform).Platform())
	defer done()
	if fault != "" {
		return fault
	}
	if !look.Touch {
		return "" // the Mac has no loading picture
	}
	FitScreen()
	look.FollowTheme()
	for frames := 0; !g.homePage.PaintAhead(); frames++ {
		if frames > 10000 {
			return "the start screen's pictures are never ready"
		}
		time.Sleep(2 * time.Millisecond)
	}
	before := len(kit.PaintedLate())
	g.Draw()
	if late := kit.PaintedLate()[before:]; len(late) > 0 {
		return fmt.Sprintf("the first frame paints pictures: %q", late)
	}
	return ""
}
