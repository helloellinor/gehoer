package game

import (
	"strings"

	"gehoer/internal/commons"
	"gehoer/internal/effects"
	"gehoer/internal/kit"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the flashes stand: words written by the staff, letter by letter,
// as the voice says them (effects.Popup draws them). On a given screen they
// all have one size, whatever they say (layout.PraiseRoom); their moods
// differ in colour and in how they move.

// praiseCentred writes the flashes on the question's screen, upright, with
// their middle over the staff's. Else they begin at its left end, as they
// do lying down and on the Mac: there they lie over the staff, and the
// notes are in the middle.
var praiseCentred = true

// flashWords shows words for a moment: the written feedback, as a flash and
// not a line that stays. It is called as the voice says them (see speak).
// Away from the stave, they flash in the middle of what is shown.
func (g *Game) flashWords(text string, st voice.Style, at float64) {
	room := g.praiseRoom()
	lines := g.praiseLines(text, room)
	w := float32(0) // the widest line's
	for _, line := range lines {
		w = max(w, kit.Measure(g.TitleFont, line,
			room.Size*look.TextScale()))
	}
	p := effects.Popup{Text: strings.Join(lines, "\n"), At: at,
		Size: room.Size, Pitch: room.Pitch,
		Colour: st.Color, Level: st.Level}
	middle := room.Room.X + room.Room.Width/2
	switch g.Screen {
	case commons.ScreenExercise:
		// always the same spot by the staff
		upright := look.Touch && look.Portrait()
		p.Slot, p.Centred = true, praiseCentred && upright
		p.X, p.Y = room.Room.X, room.Caps(len(lines))
		sparks := p.X + w/2
		if p.Centred {
			p.X, sparks = middle, middle
		}
		p.Most = room.Most
		if w > 0 && p.Most > 0 {
			p.Most = min(p.Most, room.Room.Width/w)
		}
		g.stage.Flash(p, rl.NewVector2(sparks, p.Y+
			(float32(len(lines)-1)*room.Pitch+
				g.CapHeight(g.TitleFont, room.Size))/2), &g.Kit)
	case commons.ScreenGameOver, commons.ScreenReviewDone,
		commons.ScreenResult:
		// one spot, centred like the rest of the screen: in the middle
		// of the room between the rank panel and the buttons; a new
		// flash takes it from the one before. Here they are plain,
		// whatever their mood
		p.Slot, p.Centred, p.Level = true, true, 0
		p.X, p.Y = middle, room.Caps(len(lines))
		g.stage.Flash(p, rl.NewVector2(middle, g.board.Layout().FlashY),
			&g.Kit)
	default:
		// elsewhere: in the middle, a little below
		p.X = middle
		p.Y = look.ScreenHeight*0.62 + st.Down
		g.stage.Flash(p, rl.NewVector2(p.X, p.Y), &g.Kit)
	}
}

// praiseLines is text as it is written in room: broken where it is full.
func (g *Game) praiseLines(text string, room layout.PraiseRoom) []string {
	return kit.LinesAsWritten(g.TitleFont, text, room.Size,
		room.Room.Width)
}

// flashFits reports whether there is room for text in the flash spot.
func (g *Game) flashFits(text string) bool {
	room := g.praiseRoom()
	return len(g.praiseLines(text, room)) <= room.Lines
}

// praiseRoom is the room of the flashes on the screen shown.
func (g *Game) praiseRoom() layout.PraiseRoom {
	size, ts := float32(layout.PraiseSize), look.TextScale()
	caps := g.CapHeight(g.TitleFont, size)
	switch {
	case g.Screen != commons.ScreenExercise:
		// between the margins, the capitals' middle at the board's
		// FlashY; the pages with none use only the width and the size
		top := g.board.Layout().FlashY - caps/2
		return layout.LayPraise(look.Pad, top,
			look.ScreenWidth-2*look.Pad, size, 1, ts)
	case look.Touch:
		return g.phoneLayoutNow().Praise
	}
	// on the Mac, as on the phone lying down, in the staff's own room over
	// its lines: the piano is under it
	st := g.macStaff()
	r := nudged("blinkord", rl.NewRectangle(st.X, st.Y, st.Width, caps))
	return layout.LayPraise(r.X, r.Y, r.Width, size, 1, ts)
}

// flashSpot is where the flashes are written on the question's screen: its
// left edge and where the capitals begin, and how wide a flash may be.
func (g *Game) flashSpot() (x, y, w float32) {
	p := g.praiseRoom()
	return p.Room.X, p.Caps(1), p.Room.Width
}
