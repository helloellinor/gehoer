package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/effects"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the flashes stand: words written by the staff, letter by letter,
// as the voice says them (effects.Popup draws them).

// flashWords shows words on the stave for a moment: the written feedback,
// as a flash and not a line that stays. It is called as the voice says
// them (see speak). Long words are made smaller to fit; away from the
// stave, they flash in the middle of what is shown.
func (g *Game) flashWords(text string, st voice.Style, at float64) {
	f := g.TitleFont
	p := effects.Popup{Text: text, At: at, Size: st.Size,
		Colour: st.Color, Level: st.Level}
	switch g.Screen {
	case commons.ScreenExercise:
		// always the same spot by the staff, written from its left edge
		x, y, w := g.flashSpot()
		p.Size = g.flashSize(text, st.Size, w)
		p.X, p.Y, p.Slot = x, y, true
		g.stage.Flash(p, rl.NewVector2(x+g.WidthIn(f, text, p.Size)/2,
			y+g.CapHeight(f, p.Size)/2), &g.Kit)
	case commons.ScreenGameOver, commons.ScreenReviewDone,
		commons.ScreenResult:
		// one spot, centred like the rest of the screen: in the middle
		// of the room between the rank panel and the buttons; a new
		// flash takes it from the one before. Here they are plain,
		// whatever their mood
		p.Size = g.flashSize(text, st.Size, look.ScreenWidth-2*look.Pad)
		w := g.WidthIn(f, text, p.Size)
		mid := g.boardLayoutNow().flashY
		p.X = look.ScreenWidth/2 - w/2 + g.InkLeft(f, text, p.Size)
		p.Y = mid - g.CapHeight(f, p.Size)/2
		p.Slot, p.Level = true, 0
		g.stage.Flash(p, rl.NewVector2(look.ScreenWidth/2, mid), &g.Kit)
	default:
		// elsewhere: in the middle, a little below
		p.X = look.ScreenWidth / 2
		p.Y = look.ScreenHeight*0.62 + st.Down
		g.stage.Flash(p, rl.NewVector2(p.X, p.Y), &g.Kit)
	}
}

// flashSize is size, or as much smaller as text needs to be w wide at
// most.
func (g *Game) flashSize(text string, size, w float32) float32 {
	for size > 16 && g.WidthIn(g.TitleFont, text, size) > w {
		size--
	}
	return size
}

// flashFits reports whether text stands in the flash spot without being
// made much smaller than asked (flashWords shrinks it to fit).
func (g *Game) flashFits(text string, size float32) bool {
	w := look.ScreenWidth - 2*look.Pad
	if g.Screen == commons.ScreenExercise {
		_, _, w = g.flashSpot()
	}
	return g.WidthIn(g.TitleFont, text, size*0.8) <= w
}

// flashSpot is where the flashes are written: the left edge of the staff
// and where the capitals begin, at the top of the room over the staff; and
// how wide a flash may be.
func (g *Game) flashSpot() (x, y, w float32) {
	if !look.Touch {
		// on the Mac, as on the phone lying down, in the staff's own room
		// over its lines: the piano is under it
		st := g.macStaff()
		r := nudged("blinkord", rl.NewRectangle(st.X, st.Y, st.Width, g.CapHeight(g.TitleFont, 56)))
		return r.X, r.Y, r.Width
	}
	s := g.phoneLayoutNow().Staff
	zoom := s.Height / (layout.StaffBlockBottom - layout.StaffBlockTop)
	w = (g.staffWidth() + g.phoneLayoutNow().StaffSnap) * zoom
	return s.X + s.Width/2 - w/2, s.Y, w
}
