package game

import (
	"cmp"
	"slices"

	"gehoer/internal/commons"
	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/notation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// On the pages with a staff of their own, the tone ladder's, the signatures'
// and neste steg's, the words that flash keep clear of the notes on it. They
// have one spot, over the staff, and stand there whenever it is free. A note
// high on its ledger lines or the top of the clef may reach into it; then
// they stand where there is room: a little higher, under the staff, or
// further along. When the staff changes under words that stand there, they
// are placed anew, if they are in the way (keepWordsClear). By a question
// they have a room of their own instead (flashroom.go).

// flashAt writes a flash at a size, in its usual spot as the screen is now,
// its lines broken at a share of the width there is, 1 for all of it; mid is
// its middle.
type flashAt func(size, share float32) (p effects.Popup, mid rl.Vector2)

// flashing is how the flash now by the staff was written, to place it anew.
type flashing struct {
	usual flashAt
	size  float32
	staff staffSeen // the staff it was placed by
}

// staffPage is a page of its own with a staff. A new page has its words
// kept clear of its notes when it has these and is named in staffPageNow.
type staffPage interface {
	// StaffLines is where the staff's lines stand on the canvas.
	StaffLines() rl.Rectangle
	// StaffBoxes are the boxes round the ink seen on the staff.
	StaffBoxes() []rl.Rectangle
	// StaffSeen changes whenever what is seen on the staff does.
	StaffSeen() [4]int
	// StaffFree is the room round the staff: from what stands over it
	// to what stands under it and beside it.
	StaffFree() rl.Rectangle
}

// staffPageNow is the page now open, if it is one with a staff.
func (g *Game) staffPageNow() (staffPage, bool) {
	switch g.Screen {
	case commons.ScreenStep:
		return &g.ladderPage, true
	case commons.ScreenKeySig:
		return &g.signaturePage, true
	case commons.ScreenScaleSteps:
		return &g.nextstepPage, true
	}
	return nil, false
}

// staffSeen is all that decides what is seen on the staff, and where it
// stands. It is compared in every frame while words flash, which costs less
// than to work out the notes.
type staffSeen struct {
	screen   commons.Screen
	question [4]int
	lines    rl.Rectangle
	foot     float32 // where the room under it ends
}

// staffSeenNow is the staff of page p as it is now seen.
func (g *Game) staffSeenNow(p staffPage) staffSeen {
	room := g.besideStaff(p)
	return staffSeen{screen: g.Screen, question: p.StaffSeen(),
		lines: p.StaffLines(), foot: room.Y + room.Height}
}

// flashClear shows the flash that usual writes on page, at the size given,
// where it lies over nothing.
func (g *Game) flashClear(page staffPage, usual flashAt, size float32) {
	g.flashing = flashing{usual, size, g.staffSeenNow(page)}
	p, mid := g.clearSpot(page)
	g.stage.Flash(p, mid, &g.Kit)
}

// clearSpot is the flash g.flashing where it lies over nothing: in its
// usual spot, or elsewhere by the staff. Where a long line has room nowhere
// it is broken, and then made smaller, but no smaller than it can be read;
// if that does not help either, it stands in its usual spot.
func (g *Game) clearSpot(page staffPage) (effects.Popup, rl.Vector2) {
	const readable, broken = 24, 0.6
	usual, size := g.flashing.usual, g.flashing.size
	if g.TitleFont.Texture.ID == 0 {
		return usual(size, 1) // no window: nothing can be measured
	}
	room := g.besideStaff(page)
	first, _ := usual(size, 1)
	lines, taken := g.takenByStaff(page, room, first.Jumps())
	for s := size; s >= min(size, readable); s -= 2 {
		for _, share := range [...]float32{1, broken} {
			p, mid := usual(s, share)
			by, ok := roomFor(p.Inks(&g.Kit), taken, lines, room)
			if ok {
				p.X, p.Y = p.X+by.X, p.Y+by.Y
				return p, rl.Vector2Add(mid, by)
			}
		}
	}
	return usual(size, 1)
}

// keepWordsClear places the words by the staff anew when something has come
// on the staff where they stand. Words that already fade with the question
// they belong to are gone at once instead.
func (g *Game) keepWordsClear() {
	page, ok := g.staffPageNow()
	if !ok || g.flashing.usual == nil {
		return
	}
	i := slices.IndexFunc(g.stage.Popups,
		func(p effects.Popup) bool { return p.Slot })
	if i < 0 {
		return
	}
	seen := g.staffSeenNow(page)
	if seen == g.flashing.staff {
		return
	}
	g.flashing.staff = seen
	now := g.stage.Popups[i]
	inks := now.Inks(&g.Kit)
	if len(inks) == 0 {
		return // no window: nothing can be measured
	}
	_, taken := g.takenByStaff(page, g.besideStaff(page), now.Jumps())
	if !anyOver(inks, taken, 0, 0) {
		return
	}
	if now.Cut > 0 {
		g.stage.Popups = slices.Delete(g.stage.Popups, i, i+1)
		return
	}
	p, mid := g.clearSpot(page)
	p.Hold = now.Hold
	g.stage.Flash(p, mid, &g.Kit)
}

// takenByStaff is where the staff's lines stand on the canvas, and all that
// words may not lie over: the lines, the ink of what is on them, and what
// stands under the room for words.
//
// On a phone the staff stands still while all else jumps (Stage.Offset).
// With jumps set the words come with a jump, and need that much more room
// to the staff.
func (g *Game) takenByStaff(page staffPage, room rl.Rectangle, jumps bool) (
	lines rl.Rectangle, taken []rl.Rectangle) {
	lines = page.StaffLines()
	taken = append(page.StaffBoxes(), lines)
	if jumps && look.Touch {
		for i := range taken {
			taken[i].Y -= effects.JumpDown
			taken[i].Height += effects.JumpDown + effects.JumpUp
		}
	}
	taken = append(taken, rl.NewRectangle(0, room.Y+room.Height+
		look.Small/2, look.ScreenWidth, look.ScreenHeight))
	if !look.Touch {
		taken = append(taken, g.Esc)
	}
	return lines, taken
}

// staffLines is where the lines of the staff now shown stand on the canvas.
func (g *Game) staffLines() rl.Rectangle {
	if p, ok := g.staffPageNow(); ok {
		return p.StaffLines()
	}
	v := g.staffNow()
	return notation.PlaceStaff(v.Length, v.Room).LinesOnCanvas(v.Length)
}

// roomFor is how far a text whose letters are inks must move to lie in room
// and over nothing that is taken, and whether there is such a place. It
// moves as little to the side as it can: first straight up, or down under
// the staff, whose lines are given.
func roomFor(inks, taken []rl.Rectangle, lines, room rl.Rectangle) (
	rl.Vector2, bool) {
	if len(inks) == 0 {
		return rl.Vector2{}, true // not measured
	}
	all := look.Union(inks...)
	right, foot := room.X+room.Width, room.Y+room.Height
	ups := []float32{0, lines.Y - look.Small - all.Y - all.Height,
		room.Y - all.Y, foot - all.Y - all.Height}
	asides := []float32{0}
	for _, t := range taken {
		asides = append(asides, t.X+t.Width+look.Small/2-all.X,
			t.X-look.Small/2-all.X-all.Width)
	}
	slices.SortFunc(asides[1:], func(a, b float32) int {
		return cmp.Compare(max(a, -a), max(b, -b))
	})
	for _, dx := range asides {
		if x := all.X + dx; dx != 0 &&
			(x < room.X || x+all.Width > right) {
			continue
		}
		for _, dy := range ups {
			y := all.Y + dy
			if dy != 0 && (y < room.Y-0.5 ||
				y+all.Height > foot+0.5) {
				continue
			}
			if !anyOver(inks, taken, dx, dy) {
				return rl.NewVector2(dx, dy), true
			}
		}
	}
	return rl.Vector2{}, false
}

// anyOver reports whether any of the inks, moved by dx and dy, lies over
// any that is taken, or so near that they touch.
func anyOver(inks, taken []rl.Rectangle, dx, dy float32) bool {
	const air = 2
	for _, a := range inks {
		a.X, a.Y = a.X+dx-air, a.Y+dy-air
		a.Width, a.Height = a.Width+2*air, a.Height+2*air
		for _, b := range taken {
			if rl.CheckCollisionRecs(a, b) {
				return true
			}
		}
	}
	return false
}

// besideStaff is the room where words may flash by the staff of page: from
// what stands over it to what stands under it.
func (g *Game) besideStaff(page staffPage) rl.Rectangle {
	r := page.StaffFree()
	x, w, top, foot := r.X, r.Width, r.Y, r.Y+r.Height
	if !look.Touch {
		x, _, w = g.flashSpot()
		top = max(top, g.Esc.Y) // the title is over the back button
	}
	top, foot = top+look.Small/2, foot-look.Small/2
	return rl.NewRectangle(x, top, w, foot-top)
}
