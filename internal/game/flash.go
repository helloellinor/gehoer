package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/kit"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/voice"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The flashes: words written by the staff, letter by letter, as the
// voice says them.

// flashWords shows words on the stave for a moment: the written feedback,
// as a flash and not a line that stays. It is called as the voice says
// them (see speak). Long words are made smaller to fit; away from the
// stave, they flash in the middle of what is shown.
func (g *Game) flashWords(text string, st voice.Style, at float64) {
	// elsewhere: in the middle, a little below
	var cx, cy float32 = look.ScreenWidth / 2, look.ScreenHeight * 0.62
	switch g.Screen {
	case commons.ScreenExercise:
		// always the same spot by the staff, written from its left edge
		x, y, w := g.flashSpot()
		size := st.Size
		for size > 16 && g.WidthIn(g.TitleFont, text, size) > w {
			size--
		}
		g.setFlash(popup{text: text, x: x, y: y, at: at, size: size, color: st.Color, big: true, slot: true},
			rl.NewVector2(x+g.WidthIn(g.TitleFont, text, size)/2, y+g.CapHeight(g.TitleFont, size)/2))
		g.juice.pops[len(g.juice.pops)-1].level = st.Level
		return
	case commons.ScreenGameOver, commons.ScreenReviewDone, commons.ScreenResult:
		// one spot, centred like the rest of the screen: in the middle of the
		// room between the rank panel and the buttons; a new flash takes it
		// from the one before
		size := st.Size
		for size > 16 && g.WidthIn(g.TitleFont, text, size) > look.ScreenWidth-2*look.Pad {
			size--
		}
		w := g.WidthIn(g.TitleFont, text, size)
		x := look.ScreenWidth/2 - w/2 + g.InkLeft(g.TitleFont, text, size)
		mid := g.boardLayoutNow().flashY
		y := mid - g.CapHeight(g.TitleFont, size)/2
		g.setFlash(popup{text: text, x: x, y: y, at: at, size: size, color: st.Color, big: true, slot: true},
			rl.NewVector2(look.ScreenWidth/2, mid))
		return
	}
	g.juice.pops = append(g.juice.pops, popup{text: text, x: cx, y: cy + st.Down, at: at, size: st.Size, color: st.Color, big: true})
	g.juice.flashCentre = rl.NewVector2(cx, cy+st.Down)
	g.juice.pops[len(g.juice.pops)-1].level = st.Level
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

// holdFlash keeps the flash just written standing at least d seconds: as
// long as the voice takes to say it, so it can be read along to the end.
func (g *Game) holdFlash(d float64) {
	if n := len(g.juice.pops); n > 0 && g.juice.pops[n-1].big {
		g.juice.pops[n-1].hold = d
	}
}

// setFlash puts p in the flash spot, in place of the flash before it, and
// keeps its centre for the sparks that go with it.
func (g *Game) setFlash(p popup, centre rl.Vector2) {
	keep := g.juice.pops[:0]
	for _, q := range g.juice.pops {
		if !q.slot {
			keep = append(keep, q)
		}
	}
	g.juice.pops = append(keep, p)
	g.juice.flashCentre = centre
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

// drawLively draws the first n letters of a strong flash, one by one,
// t seconds after it began. Level 1 swells softly, 2 beats once, as the
// last letter lands;
// 3 dances too, the letters bobbing in a wave; 4 does both and each
// letter runs through the colours of the game.
func (g *Game) drawLively(p popup, font rl.Font, n int, x, y float32,
	t float64, c, edge rl.Color) {
	runes := []rune(p.text)
	size := p.size
	// the beat: a swell when the word is written out whole
	done := float64(len(runes)) / typeRate
	size *= swell(t-done, moodBeat(p.level))
	around := [][2]float32{{-3, 0}, {3, 0}, {0, -3}, {0, 3}}
	for i := range n {
		// measured as written: a piece is no word to translate
		left := kit.Measure(font, string(runes[:i]), size*look.TextScale())
		dy := float32(0)
		if p.level >= 3 {
			dy = 5 * float32(math.Sin(t*9-float64(i)*0.7))
		}
		ink := c
		if p.level >= 4 {
			ink = moodInk(p.level, t, i)
			ink.A = c.A
		}
		ch := string(runes[i])
		lx, ly := x+left, y+dy-(size-p.size)*0.6
		for _, d := range around {
			kit.DrawLetters(font, ch, lx+d[0], ly+d[1], size, edge)
		}
		kit.DrawLetters(font, ch, lx, ly, size, ink)
	}
}

// easeInOut eases t from 0 to 1: slow at the start and the end.
func easeInOut(t float64) float64 {
	t = min(1, max(0, t))
	return t * t * (3 - 2*t)
}

// flashCut is how long a flash takes to fade when the question it belongs
// to goes, together with its notes.
const flashCut = 0.35

// fadeFlashes makes the flashes now standing fade with the question.
func (g *Game) fadeFlashes(now float64) {
	for i := range g.juice.pops {
		if g.juice.pops[i].big && g.juice.pops[i].cut == 0 {
			g.juice.pops[i].cut = now
		}
	}
}

// flashesWritten is when the flashes now standing are written out to their
// last letter, and a moment to see them whole: not before then does an
// answer go on by itself.
func (g *Game) flashesWritten() float64 {
	t := 0.0
	for _, p := range g.juice.pops {
		if p.big && p.cut == 0 {
			t = max(t, p.at+float64(len([]rune(p.text)))/typeRate+0.35)
		}
	}
	return t
}

// typeRate is how many letters a second a flash is written at.
const typeRate = 26
