package commons

import (
	"fmt"

	"gehoer/internal/look"
	"gehoer/internal/praise"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The rank, as the home screen and the boards show it; the ranks' maths
// is in internal/praise.

// DrawRankLine draws the rank's name, and on the right the points towards
// the next, or the name only when width is 0; the bar is the bottom edge
// of the container it stands in.
func (s *State) DrawRankLine(xp int, x, y, width, size float32,
	ink rl.Color) {
	rank, into, cost := praise.RankOf(xp)
	s.TextIn(s.ButtonFont, praise.RankName(rank), x, y, size, ink)
	if width <= 0 {
		return // the name only
	}
	next := fmt.Sprintf("%d / %d", into, cost)
	s.TextRight(next, x+width, y+(size-18)*look.TextScale()/2, 18,
		look.Muted)
}
