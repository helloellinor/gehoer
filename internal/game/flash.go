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
	case commons.ScreenExercise, commons.ScreenStep,
		commons.ScreenKeySig, commons.ScreenRhythm:
		// always the same spot, from the staff's left end (the user
		// chose it from pictures, 2026-12-26)
		p.Slot = true
		p.X, p.Y = room.Room.X, room.Caps(len(lines))
		p.Most = room.Most
		if w > 0 && p.Most > 0 {
			p.Most = min(p.Most, room.Room.Width/w)
		}
		g.stage.Flash(p, rl.NewVector2(p.X+w/2, p.Y+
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
	switch g.Screen {
	case commons.ScreenExercise:
		if look.Touch {
			return g.phoneLayoutNow().Praise
		}
		p := g.macLayoutNow().Praise
		r := nudged("blinkord", p.Room)
		return p.MovedTo(r.X, r.Y)
	case commons.ScreenStep:
		if look.Touch {
			return g.ladderPage.Layout().Praise
		}
		return g.macLayoutNow().Praise
	case commons.ScreenKeySig:
		if look.Touch {
			return g.signaturePage.Layout().Praise
		}
		return g.macLayoutNow().Praise
	case commons.ScreenRhythm:
		return g.rhythmPage.PraiseRoom()
	}
	// between the margins, the capitals' middle at the board's FlashY; the
	// pages with none use only the width and the size
	top := g.board.Layout().FlashY - caps/2
	return layout.LayPraise(look.Pad, top, look.ScreenWidth-2*look.Pad,
		size, 1, ts)
}

// flashSpot is where the flashes are written on the question's screen: its
// left edge and where the capitals begin, and how wide a flash may be.
func (g *Game) flashSpot() (x, y, w float32) {
	p := g.praiseRoom()
	return p.Room.X, p.Caps(1), p.Room.Width
}
