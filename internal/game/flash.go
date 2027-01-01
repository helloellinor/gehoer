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

// Where the flashes stand: words written letter by letter, as the voice says
// them (effects.Popup draws them). Where there is a piano they are burnt into
// its wood (flashwood.go); here are the pages that have none.

// flashWords shows words for a moment: the written feedback, as a flash and
// not a line that stays. It is called as the voice says them (see speak).
func (g *Game) flashWords(text string, st voice.Style, at float64) {
	f := g.TitleFont
	p := effects.Popup{Text: text, At: at, Size: st.Size,
		Colour: st.Color, Level: st.Level, Hot: st.Hot}
	g.flashing = flashing{style: st}
	if wood, ok := g.woodNow(); ok {
		g.flashOnWood(p, wood)
		return
	}
	if g.onBoard() {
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
		return
	}
	size := g.flashLines(text, st.Size, g.wordsRoom().Width).size
	if _, staff := g.staffPageNow(); staff {
		g.flashClear(func(size, share float32) (effects.Popup,
			rl.Vector2) {
			return g.flashOnPage(p, text, size, share)
		}, size)
		return
	}
	p, mid := g.flashOnPage(p, text, size, 1)
	g.stage.Flash(p, mid, &g.Kit)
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

// wordsRoom is the room for words on the pages without a piano: where
// nothing else is written.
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
	if !look.Touch {
		return g.overMacStaff()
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

// flashSize is size, or as much smaller as text needs to be w wide at
// most.
func (g *Game) flashSize(text string, size, w float32) float32 {
	for size > 16 && g.WidthIn(g.TitleFont, text, size) > w {
		size--
	}
	return size
}

// flashFits reports whether text, on a page without a piano, stands there
// without being made much smaller than asked (flashWords shrinks it to fit);
// and on a board, whether it has room at the one size there.
func (g *Game) flashFits(text string, size float32) bool {
	w := look.ScreenWidth - 2*look.Pad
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

// overMacStaff is the room for words on the Mac's pages with a staff and no
// piano: in the staff's own room, over its lines.
func (g *Game) overMacStaff() rl.Rectangle {
	st := g.macStaff()
	left := max(st.X, layout.FlashLeft)
	return nudged("blinkord", rl.NewRectangle(left, st.Y,
		st.X+st.Width-left, g.CapHeight(g.TitleFont, 56)))
}
