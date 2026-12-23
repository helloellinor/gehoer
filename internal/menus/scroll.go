package menus

import (
	"gehoer/internal/commons"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The lists of the pages behind the home screen (a program's lessons, the
// settings) scroll as a control.List, kept in the shared state as List.

// listArea is where a menu list is shown: under the header with fingers,
// under the title and the back button on the Mac, there down to the
// window's foot.
func listArea(s *commons.State) rl.Rectangle {
	a := s.PageRoom()
	if !look.Touch {
		a.Height = look.ScreenHeight - a.Y
	}
	return a
}

// coverAboveList paints the paper over what has scrolled up out of the
// list, before the header is drawn over it.
func coverAboveList(s *commons.State) {
	top := listArea(s).Y
	if !look.Touch {
		top -= 6 // room for the first row's light lip
	}
	W, H := look.ScreenWidth, look.ScreenHeight
	above := rl.NewRectangle(-W, -H, 3*W, H+top)
	rl.DrawRectangleRec(above, look.Background)
}
