// Package menus is the home screen and the pages behind it: the
// statistics, the collection of medals, the settings and the lesson
// lists. Each page is drawn here; where a page leads when pressed (the
// navigation between screens) stays in package game.
//
// It builds on internal/commons, the state every screen shares, and
// imports nothing of package game. A page's title, the way back and the
// room under them are there too (commons.State.DrawPageHeader, PageRoom).
// What the home screen alone needs of the game round it comes in through
// HomeFrame.
package menus

import (
	"gehoer/internal/commons"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// chartArea is the room for a page of tiles and charts (the
// statistics, the collection): the room under the title,
// which on the Mac reaches down to 20 from the window's foot.
func chartArea(s *commons.State) rl.Rectangle {
	a := s.PageRoom()
	if !look.Touch {
		a.Height = look.ScreenHeight - 20 - a.Y
	}
	return a
}
