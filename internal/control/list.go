package control

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A List is a page's rows (a program's lessons, the settings) kept at
// full height, scrolling when they are taller than the screen. The
// finger drags the list; a row is chosen when the finger lets go
// without having moved, so a drag never starts a lesson.
type List struct {
	// key is the page the list belongs to: a new page starts at the top
	key string
	off float32 // how far the list is pushed up
	// vel is how fast it runs on after the finger let go, per frame
	vel float32

	down  bool // a finger that came down on the list is still down
	moved bool // that finger, or the last one, dragged the list
	// where the finger came down, and what off was then
	startY, startOff float32
	last             rl.Vector2 // where the finger was last frame

	tapped bool       // the list was tapped this frame,
	tap    rl.Vector2 // and where

	area rl.Rectangle // where the list is shown
}

const (
	// dragSlop is how far the finger may move and still tap.
	dragSlop = 14
	// glide is how much of its speed a list let go keeps each frame.
	glide = 0.94
	// slowest is the speed a gliding list stops at.
	slowest = 0.2
	// wheelStep is how far one notch of the mouse wheel moves the list.
	wheelStep = 40
)

// Off is how far the list is pushed up.
func (l *List) Off() float32 { return l.off }

// Reset forgets the page: back on it, the list starts at the top again.
func (l *List) Reset() { l.key = "" }

// Update follows the finger over a list of the given height, shown in
// area. key names the page; a new key starts the list at the top.
func (l *List) Update(key string, content float32, area rl.Rectangle) {
	if key != l.key {
		*l = List{key: key}
	}
	l.tapped, l.area = false, area
	limit := max(0, content-area.Height)
	held := rl.IsMouseButtonDown(rl.MouseButtonLeft)
	p := look.MousePos()

	// where a finger came down this frame; one already up again is a tap
	var downs []rl.Vector2
	if fingers {
		for _, t := range frameTaps {
			downs = append(downs, t.At)
		}
	} else if look.Touch && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		downs = []rl.Vector2{p}
	} // with a mouse the wheel scrolls, and a click chooses at once
	for _, d := range downs {
		if !rl.CheckCollisionPointRec(d, area) {
			continue
		}
		if !held {
			l.tap, l.tapped, l.vel = d, true, 0
			if l.moved { // the drag before it is over
				l.down, l.moved = false, false
			}
			continue
		}
		l.down, l.moved = true, false
		l.startY, l.startOff, l.last, l.vel = d.Y, l.off, d, 0
	}

	switch {
	case l.down && held:
		if abs32(p.Y-l.startY) > dragSlop {
			l.moved = true
		}
		if l.moved {
			l.vel = l.last.Y - p.Y
			l.off = l.startOff - (p.Y - l.startY)
		}
		l.last = p
	case l.down: // let go
		l.down = false
		if !l.moved {
			l.tap, l.tapped = l.last, true
		}
	default:
		l.off += l.vel
		l.vel *= glide
		if abs32(l.vel) < slowest {
			l.vel = 0
		}
	}
	if w := rl.GetMouseWheelMove(); w != 0 {
		l.off -= w * wheelStep
	}
	l.off = min(max(l.off, 0), limit)
	if l.off == 0 || l.off == limit {
		l.vel = 0
	}
}

// Scrolling reports whether the finger drags the list, or did until it
// let go: no row shows pressed then. The next finger down ends it.
func (l *List) Scrolling() bool { return l.moved }

// Chosen reports whether b was tapped: on a scrolling list when the
// finger let go on it unmoved, elsewhere as any button.
func (l *List) Chosen(b Button) bool {
	if look.Touch {
		in := rl.CheckCollisionPointRec(l.tap, b.Rect)
		if l.tapped && in {
			Click() // a row tapped in a list: as any button
		}
		return l.tapped && in
	}
	return Clicked(b) &&
		rl.CheckCollisionPointRec(look.MousePos(), l.area)
}

// RowsHeight is how tall the rows stand together, from the first's top.
func RowsHeight(rows []Button) float32 {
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

func abs32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}
