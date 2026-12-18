package game

import (
	"fmt"
	"gehoer/internal/control"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The lists of the pages behind the home screen (a program's lessons, the
// settings) keep their rows at full height and scroll when they are taller
// than the screen. The finger drags the list; a row is chosen when the
// finger lets go without having moved, so a drag never starts a lesson.

type scrollList struct {
	key      string  // the page the list belongs to: a new page starts at the top
	off      float32 // how far the list is pushed up
	vel      float32 // how fast it runs on after the finger let go, per frame
	down     bool
	moved    bool
	startY   float32
	startOff float32
	last     rl.Vector2
	tap      rl.Vector2
	tapped   bool
	area     rl.Rectangle // where the list is shown
}

var scroll scrollList

// dragSlop is how far the finger may move and still tap.
const dragSlop = 14

// update follows the finger over a list of the given height, shown in area.
func (r *scrollList) update(key string, content float32, area rl.Rectangle) {
	if key != r.key {
		*r = scrollList{key: key}
	}
	r.tapped, r.area = false, area
	limit := max(0, content-area.Height)
	held := rl.IsMouseButtonDown(rl.MouseButtonLeft)
	p := look.MousePos()

	// where a finger came down this frame; one already up again is a tap
	var downs []rl.Vector2
	if control.Taps != nil {
		downs = control.FrameTaps()
	} else if look.Touch && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		downs = []rl.Vector2{p}
	} // with a mouse the wheel scrolls, and a click chooses at once
	for _, d := range downs {
		if !rl.CheckCollisionPointRec(d, area) {
			continue
		}
		if !held {
			r.tap, r.tapped, r.vel = d, true, 0
			continue
		}
		r.down, r.moved = true, false
		r.startY, r.startOff, r.last, r.vel = d.Y, r.off, d, 0
	}

	switch {
	case r.down && held:
		if abs32(p.Y-r.startY) > dragSlop {
			r.moved = true
		}
		if r.moved {
			r.vel = r.last.Y - p.Y
			r.off = r.startOff - (p.Y - r.startY)
		}
		r.last = p
	case r.down: // let go
		r.down = false
		if !r.moved {
			r.tap, r.tapped = r.last, true
		}
	default:
		r.off += r.vel
		r.vel *= 0.94
		if abs32(r.vel) < 0.2 {
			r.vel = 0
		}
	}
	if w := rl.GetMouseWheelMove(); w != 0 {
		r.off -= w * 40
	}
	r.off = min(max(r.off, 0), limit)
	if r.off == 0 || r.off == limit {
		r.vel = 0
	}
}

// scrolling reports whether the finger is dragging the list: no row shows
// pressed then.
func (r *scrollList) scrolling() bool { return r.moved }

// chosen reports whether b was tapped: on a scrolling list when the finger
// let go on it unmoved, elsewhere as any button.
func chosen(b control.Button) bool {
	if look.Touch {
		in := rl.CheckCollisionPointRec(scroll.tap, b.Rect)
		if scroll.tapped && in {
			thwock() // a row tapped in a list: as any button
		}
		return scroll.tapped && in
	}
	return control.Clicked(b) && rl.CheckCollisionPointRec(look.MousePos(), scroll.area)
}

// rowsHeight is how tall the rows stand together, from the first's top.
func rowsHeight(rows []control.Button) float32 {
	if len(rows) == 0 {
		return 0
	}
	top, bottom := rows[0].Rect.Y, rows[0].Rect.Y
	for _, b := range rows {
		top = min(top, b.Rect.Y)
		bottom = max(bottom, b.Rect.Y+b.Rect.Height)
	}
	return bottom - top
}

// listArea is where a menu list is shown: under the header with fingers,
// under the title and the back button on the Mac.
func listArea() rl.Rectangle {
	if look.Touch {
		return menuArea()
	}
	return rl.NewRectangle(look.Margin, macRowTop, look.ScreenWidth-2*look.Margin, look.ScreenHeight-macRowTop)
}

// coverAboveList paints the paper over what has scrolled up out of the
// list, before the header is drawn over it.
func coverAboveList() {
	top := listArea().Y
	if !look.Touch {
		top -= 6 // room for the first row's light lip
	}
	rl.DrawRectangleRec(rl.NewRectangle(-look.ScreenWidth, -look.ScreenHeight, 3*look.ScreenWidth, look.ScreenHeight+top), look.Background)
}

func (g *Game) updateScroll() {
	switch g.screen {
	case screenProgram:
		rows := g.lessonRowsAt(0)
		scroll.update(fmt.Sprint("program", g.group), rowsHeight(rows)+look.Pad, listArea())
	case screenSettings:
		rows := g.settingRowsAt(0)
		scroll.update("settings", rowsHeight(rows)+3*look.Pad+18*look.TextScale(), listArea())
	default:
		scroll.key = "" // back on the page, the list starts at the top again
	}
}

func abs32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}
