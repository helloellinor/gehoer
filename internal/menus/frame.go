// Package menus is the pages behind the home screen: the statistics,
// the collection of medals, and in time the settings, the lesson lists
// and home itself. Each page is drawn here; where a page leads when pressed
// (the navigation between screens) stays in package game.
//
// It builds on internal/commons, the state every screen shares, and
// imports nothing of package game. What a page needs of the game round
// it (the title, the way back, the room under them) comes in through
// Frame, as it does for the rhythm page (internal/rhythm).
package menus

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Frame is what a menu page needs from the game around it: the parts
// every menu page shares, which stay in package game, as the exercise
// screens draw them too. It has the shape of rhythm.Frame, so one type
// in game serves both. An interface keeps the dependency one way: game
// knows menus, menus knows only this.
type Frame interface {
	// Area is the room under a menu page's title.
	Area() rl.Rectangle
	// DrawHeader draws a menu page's title, and the way back.
	DrawHeader(title string)
}

// chartArea is the room for a page of tiles and charts (the
// statistics, the collection): the frame's room under the title,
// which on the Mac reaches down to 20 from the window's foot.
func chartArea(f Frame) rl.Rectangle {
	a := f.Area()
	if !look.Touch {
		a.Height = look.ScreenHeight - 20 - a.Y
	}
	return a
}
