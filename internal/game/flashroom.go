package game

import (
	"slices"
	"strings"

	"gehoer/internal/commons"
	"gehoer/internal/effects"
	"gehoer/internal/kit"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The words that flash by a question have a room of their own, which
// nothing else comes into (layout's words.go). They all have one size there
// and one place, and never step aside for anything.

// wordsPlace is the room for words by the question now asked.
func (g *Game) wordsPlace() layout.PraiseRoom {
	if look.Touch {
		return g.phoneLayoutNow().Praise
	}
	room := g.macLayoutNow().Words
	room.MoveTo(nudged("blinkord", room.Room))
	return room
}

// flashInRoom is p with text in room, on as many lines as it takes; mid is
// its middle.
func (g *Game) flashInRoom(p effects.Popup, text string,
	room layout.PraiseRoom) (q effects.Popup, mid rl.Vector2) {
	h := headLines{g.wordLines(text, room), room.Size}
	rim := effects.OutlineOf(room.Size * look.TextScale())
	// only a single word can be wider than its room
	for h.size > 12 && h.width(g.TitleFont) > room.Room.Width-2*rim {
		h.size--
	}
	p.Text, p.Slot = strings.Join(h.lines, "\n"), true
	p.Size, p.Pitch = h.size, room.Pitch
	p.X, p.Y = room.Room.X+rim, room.Caps(len(h.lines))
	if inks := p.Inks(&g.Kit); len(inks) > 0 {
		// «É» reaches up over the room: down with it, and where a
		// tail is in the way («Électrique,») a little smaller too
		r, ink := room.Room, look.Union(inks...)
		for ink.Height > r.Height && p.Size > 10 {
			p.Size--
			ink = look.Union(p.Inks(&g.Kit)...)
		}
		h.size = p.Size
		p.Y += max(0, r.Y-ink.Y)
	}
	tall := float32(len(h.lines)-1)*p.Pitch +
		g.CapHeight(g.TitleFont, h.size)
	return p, rl.NewVector2(p.X+h.width(g.TitleFont)/2, p.Y+tall/2)
}

// wordLines is text broken where a line of room is full.
func (g *Game) wordLines(text string, room layout.PraiseRoom) []string {
	rim := effects.OutlineOf(room.Size * look.TextScale())
	return kit.LinesAsWritten(g.TitleFont, text, room.Size,
		room.Room.Width-2*rim)
}

// wordsFit reports whether text has room by the question now asked. One that
// has not is shown in parts, one after the other (voice.Parts).
func (g *Game) wordsFit(text string) bool {
	room := g.wordsPlace()
	return len(g.wordLines(text, room)) <= room.Lines
}

// keepWordsInRoom moves the words with their room, when the window has a new
// shape, the phone has turned or another kind of question has come. Words
// that already fade with the question before are gone at once instead.
func (g *Game) keepWordsInRoom() {
	if g.Screen != commons.ScreenExercise {
		return
	}
	i := slices.IndexFunc(g.stage.Popups,
		func(p effects.Popup) bool { return p.Slot })
	if i < 0 {
		return
	}
	room := g.wordsPlace()
	if room == g.wordsRoomed {
		return
	}
	g.wordsRoomed = room
	p := g.stage.Popups[i]
	if p.Cut > 0 {
		g.stage.Popups = slices.Delete(g.stage.Popups, i, i+1)
		return
	}
	text := strings.ReplaceAll(p.Text, "\n", " ")
	if !g.wordsFit(text) {
		// fewer lines than before: in parts from here on, each when its
		// words are said
		g.flashSaid(text, voice.Style{Size: p.Size, Color: p.Colour,
			Level: p.Level}, p.At, p.Hold)
		return
	}
	// shown anew, as its letters are measured line by line; it keeps the
	// moment it began, and is written on from where it was
	p, mid := g.flashInRoom(p, text, room)
	g.stage.Flash(p, mid, &g.Kit)
}
