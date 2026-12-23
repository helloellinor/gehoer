package game

// On the answers page of a Vekeprøve a missed question's row has two
// names: the interval asked, and yours. On a phone held upright «vesle
// sekund» and «stor sekund» nearly touched there, and read as one name.
//
// This check places every two names that can meet, in every language and
// every window of the golden table, and measures the room between them. It
// needs the font, and so a window: TestMain makes it.

import (
	"fmt"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// answerNamesMade is what TestMain found wrong.
var answerNamesMade []string

// makeAnswerNames runs the check in one window.
func makeAnswerNames() (found []string) {
	windows := tableWindows()
	now := windows[0]
	p := new(fakePlatform).Platform()
	p.WindowSize = func() (float32, float32) { return now.w, now.h }
	p.DrawScale = func() float32 { return 1 }
	p.Cutout = func() [4]float32 { return now.hole }
	p.ScreenCorner = func() float32 { return now.corner }
	g, done, fault := hiddenGame(p)
	defer done()
	if fault != "" {
		return []string{fault}
	}
	g.PreviewWeeklyTestAnswers()
	for _, now = range windows {
		FitScreen()
		rows := g.board.AnswerRows()
		if len(rows) == 0 {
			found = append(found, now.name+": no rows")
			continue
		}
		for _, l := range localization.Languages {
			g.Tongue = l
			f := answerNamesFault(g, rows[0].Rect)
			if f != "" {
				found = append(found,
					now.name+", "+l.Name+": "+f)
			}
		}
	}
	return found
}

// answerNamesFault tells of the first two names that stand too close on
// row, or too near its edges; "" when none do.
func answerNamesFault(g *Game, row rl.Rectangle) string {
	names := drill.Shapes[drill.KindInterval]
	for a := range drill.Heard {
		for y := range drill.Heard {
			if a == y {
				continue // a right answer is named once
			}
			asked, yours := g.board.AnswerNames(row, a, y)
			f := namesTooClose(row, asked, yours)
			if f != "" {
				return fmt.Sprintf("%q and %q: %s",
					g.Tr(names[a].Name),
					g.Tr(names[y].Name), f)
			}
		}
	}
	return ""
}

// namesTooClose tells what is wrong with where two names stand on row.
// They must be clear of each other beside, or one under the other with
// their left edges in line.
func namesTooClose(row, asked, yours rl.Rectangle) string {
	beside := yours.X - (asked.X + asked.Width)
	under := yours.Y - (asked.Y + asked.Height)
	if beside < look.Pad && under < look.Small {
		return fmt.Sprintf("%.1f beside, %.1f under", beside, under)
	}
	if under >= look.Small && yours.X != asked.X {
		return fmt.Sprintf("two lines, beginning at %.1f and %.1f",
			asked.X, yours.X)
	}
	const in = look.Small
	for _, r := range []rl.Rectangle{asked, yours} {
		if r.X < row.X+in || r.X+r.Width > row.X+row.Width-in ||
			r.Y < row.Y+in ||
			r.Y+r.Height > row.Y+row.Height-in {
			return "too near the row's edge"
		}
	}
	return ""
}

// TestAnswerNames tells what makeAnswerNames found.
func TestAnswerNames(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the names need a window: " + windowSkip)
	}
	for _, w := range answerNamesMade {
		t.Error(w)
	}
}
