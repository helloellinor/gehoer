package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The lists of the pages behind the home screen (a program's lessons, the
// settings) scroll as a control.List, kept in core as g.list.

// listArea is where a menu list is shown: under the header with fingers,
// under the title and the back button on the Mac.
func listArea() rl.Rectangle {
	if look.Touch {
		return menuArea()
	}
	const m = look.Margin
	return rl.NewRectangle(m, macRowTop,
		look.ScreenWidth-2*m, look.ScreenHeight-macRowTop)
}

// coverAboveList paints the paper over what has scrolled up out of the
// list, before the header is drawn over it.
func coverAboveList() {
	top := listArea().Y
	if !look.Touch {
		top -= 6 // room for the first row's light lip
	}
	W, H := look.ScreenWidth, look.ScreenHeight
	above := rl.NewRectangle(-W, -H, 3*W, H+top)
	rl.DrawRectangleRec(above, look.Background)
}

func (g *Game) updateScroll() {
	switch g.Screen {
	case commons.ScreenProgram:
		rows := g.lessonRowsAt(0)
		h := control.RowsHeight(rows) + look.Pad
		g.List.Update(fmt.Sprint("program", g.Group), h, listArea())
	case commons.ScreenSettings:
		rows := g.settingRowsAt(0)
		h := control.RowsHeight(rows) + 3*look.Pad + 18*look.TextScale()
		g.List.Update("settings", h, listArea())
	default:
		g.List.Reset() // back on the page, the list starts at the top
	}
}
