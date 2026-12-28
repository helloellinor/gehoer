package game

import (
	"strings"

	"gehoer/internal/commons"
	"gehoer/internal/effects"
	"gehoer/internal/kit"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/notation"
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
		_, _, w := g.flashSpot()
		size := g.flashLines(text, st.Size, w).size
		if uprightNow() { // there they all have one
			size = g.praiseRoom(text).Size
		}
		g.flashClear(func(size, share float32) (effects.Popup,
			rl.Vector2) {
			if uprightNow() {
				return g.flashInRoom(p, text, size, share)
			}
			return g.flashOver(p, text, size, share)
		}, size)
	case commons.ScreenGameOver, commons.ScreenReviewDone,
		commons.ScreenResult:
		// one spot, centred like the rest of the screen: in the middle
		// of the room between the rank panel and the buttons; a new
		// flash takes it from the one before. Here they are plain,
		// whatever their mood, and all of one size
		p.Size = g.flashSize(text, boardWords(),
			look.ScreenWidth-2*look.Pad)
		w := g.WidthIn(f, text, p.Size)
		mid := g.board.Layout().FlashY
		p.X = look.ScreenWidth/2 - w/2 + g.InkLeft(f, text, p.Size)
		p.Y = mid - g.CapHeight(f, p.Size)/2
		p.Slot, p.Level = true, 0
		g.stage.Flash(p, rl.NewVector2(look.ScreenWidth/2, mid), &g.Kit)
	default:
		size := g.flashLines(text, st.Size, g.wordsRoom().Width).size
		if g.staffShownNow() {
			g.flashClear(func(size, share float32) (effects.Popup,
				rl.Vector2) {
				return g.flashOnPage(p, text, size, share)
			}, size)
			return
		}
		p, mid := g.flashOnPage(p, text, size, 1)
		g.stage.Flash(p, mid, &g.Kit)
	}
}

// linesAt is text at a size in a room w wide, as flashLines sets it; with a
// share under 1 its lines are broken at that share of the room.
func (g *Game) linesAt(text string, size, w, share float32) headLines {
	if share < 1 {
		return headLines{kit.LinesAsWritten(g.TitleFont, text, size,
			share*w), size}
	}
	return g.flashLines(text, size, w)
}

// flashOnPage is p with text on a page of its own: in the middle of the
// page's room for words.
func (g *Game) flashOnPage(p effects.Popup, text string,
	size, share float32) (effects.Popup, rl.Vector2) {
	f, r := g.TitleFont, g.wordsRoom()
	h := g.linesAt(text, size, r.Width, share)
	pitch := h.size * look.TextScale() * titlePitch
	more := float32(len(h.lines)-1) * pitch
	p.Text, p.Size = strings.Join(h.lines, "\n"), h.size
	w, tall := h.width(f), g.CapHeight(f, h.size)+more
	mid := rl.NewVector2(r.X+r.Width/2, r.Y+r.Height/2)
	p.X = mid.X - w/2 + g.InkLeft(f, h.lines[0], h.size)
	p.Y, p.Pitch, p.Slot = mid.Y-tall/2, pitch, true
	return p, mid
}

// flashOver is p with text over the staff, written from its left edge, or
// higher where the staff's lines are in the way.
func (g *Game) flashOver(p effects.Popup, text string,
	size, share float32) (effects.Popup, rl.Vector2) {
	f := g.TitleFont
	x, y, w := g.flashSpot()
	h := g.linesAt(text, size, w, share)
	pitch := h.size * look.TextScale() * titlePitch
	tall := g.CapHeight(f, h.size) + float32(len(h.lines)-1)*pitch
	if look.Touch {
		// on a wide, low staff there is less room of its own over the
		// lines than over it
		tail := 0.2 * h.size * look.TextScale() // of a «g»
		y = max(min(y, g.staffLines().Y-look.Small-tail-tall),
			g.phoneLayoutNow().Head.Bottom()+look.Small)
	}
	p.Text, p.Size = strings.Join(h.lines, "\n"), h.size
	p.X, p.Y, p.Pitch, p.Slot = x, y, pitch, true
	return p, rl.NewVector2(x+h.width(f)/2, y+tall/2)
}

// flashLines is text as it flashes in a room w wide: on one line, made
// smaller to fit, or on two where it would be too small to read.
func (g *Game) flashLines(text string, size, w float32) headLines {
	const readable, least = 24, 12
	f := g.TitleFont
	for s := size; s >= min(size, readable); s-- {
		h := headLines{[]string{text}, s}
		if h.width(f) <= w {
			return h
		}
	}
	for s := min(size, readable); ; s-- {
		h := headLines{kit.LinesAsWritten(f, text, s, w), s}
		if s <= least || len(h.lines) <= 2 && h.width(f) <= w {
			return h
		}
	}
}

// wordsRoom is the room for words on the pages that are not the question's
// screen: where nothing else is written.
func (g *Game) wordsRoom() rl.Rectangle {
	W := look.ScreenWidth
	switch g.Screen {
	case commons.ScreenRhythm:
		return g.rhythmPage.WordsRoom()
	case commons.ScreenStep, commons.ScreenKeySig:
	default:
		return rl.NewRectangle(look.Pad, look.ScreenHeight*0.62,
			W-2*look.Pad, 0)
	}
	// over the staff, as with the other questions
	if !look.Touch {
		x, y, w := g.flashSpot()
		return rl.NewRectangle(x, y, w, g.CapHeight(g.TitleFont, 56))
	}
	r := rl.NewRectangle(2*look.Pad, g.ladderPage.Layout().Top,
		W-4*look.Pad, 2*look.Pad)
	if g.Screen == commons.ScreenKeySig {
		s := g.signaturePage.Layout().Staff
		r.Y, r.Width = s.Y, s.Width-4*look.Pad
	}
	return r
}

// boardWords is the size of the flashes on the boards that end a run: one
// for them all, so the words do not jump from part to part. The longest
// name of a rank stands whole in it on the narrowest screen.
func boardWords() float32 {
	if look.Touch {
		return 32
	}
	return 36
}

// uprightNow reports whether the phone is held upright. There the words have
// a room of their own over the staff, and one size (layout.PraiseRoom).
func uprightNow() bool { return look.Touch && look.Portrait() }

// flashInRoom is p with text in the upright screen's room for praise, from
// the staff's left end, on as many lines as it takes.
func (g *Game) flashInRoom(p effects.Popup, text string,
	size, share float32) (effects.Popup, rl.Vector2) {
	f, room := g.TitleFont, g.praiseRoom(text)
	h := headLines{kit.LinesAsWritten(f, text, size,
		share*room.Room.Width), size}
	p.Text, p.Slot = strings.Join(h.lines, "\n"), true
	p.Size, p.Pitch = size, room.Pitch*size/room.Size
	p.X, p.Y = room.Room.X, room.Caps(len(h.lines))
	tall := float32(len(h.lines)-1)*p.Pitch + g.CapHeight(f, size)
	return p, rl.NewVector2(p.X+h.width(f)/2, p.Y+tall/2)
}

// praiseRoom is the room for text upright: from the staff's left end, or,
// where it would take too many lines there, from the answers' panel's.
func (g *Game) praiseRoom(text string) layout.PraiseRoom {
	l := g.phoneLayoutNow()
	room := l.Praise
	if len(g.praiseLines(text, room)) > room.Lines {
		room.Room.Width += room.Room.X - l.Dock.X - look.Pad
		room.Room.X = l.Dock.X + look.Pad
	}
	return room
}

// praiseLines is text as it is written in room: broken where it is full.
func (g *Game) praiseLines(text string, room layout.PraiseRoom) []string {
	return kit.LinesAsWritten(g.TitleFont, text, room.Size,
		room.Room.Width)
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
// made much smaller than asked (flashWords shrinks it to fit); upright,
// where nothing is made smaller, whether its lines have room; and on a
// board, whether it has room at the one size there.
func (g *Game) flashFits(text string, size float32) bool {
	if g.Screen == commons.ScreenExercise && uprightNow() {
		room := g.praiseRoom(text)
		return len(g.praiseLines(text, room)) <= room.Lines
	}
	w := look.ScreenWidth - 2*look.Pad
	if g.Screen == commons.ScreenExercise {
		_, _, w = g.flashSpot()
	}
	if g.onBoard() {
		return g.WidthIn(g.TitleFont, text, boardWords()) <= w
	}
	return g.WidthIn(g.TitleFont, text, size*0.8) <= w
}

// onBoard reports whether a board that ends a run is shown.
func (g *Game) onBoard() bool {
	switch g.Screen {
	case commons.ScreenGameOver, commons.ScreenReviewDone,
		commons.ScreenResult:
		return true
	}
	return false
}

// flashSpot is where the flashes are written: the left edge of the staff
// and where the capitals begin, at the top of the room over the staff; and
// how wide a flash may be.
func (g *Game) flashSpot() (x, y, w float32) {
	if !look.Touch {
		// on the Mac, as on the phone lying down, in the staff's own room
		// over its lines: the piano is under it
		st := g.macStaff()
		r := nudged("blinkord", rl.NewRectangle(st.X, st.Y, st.Width,
			g.CapHeight(g.TitleFont, 56)))
		// where the staff is as far left as the back button: beside it
		if left := g.Esc.X + g.Esc.Width + look.Pad; r.X < left &&
			r.Y < g.Esc.Y+g.Esc.Height {
			return left, r.Y, r.X + r.Width - left
		}
		return r.X, r.Y, r.Width
	}
	if uprightNow() {
		p := g.phoneLayoutNow().Praise
		return p.Room.X, p.Caps(1), p.Room.Width
	}
	s := g.phoneLayoutNow().Staff
	zoom := s.Height / (notation.BlockBottom - notation.BlockTop)
	w = (g.staffWidth() + g.phoneLayoutNow().StaffSnap) * zoom
	return s.X + s.Width/2 - w/2, s.Y, w
}
