//go:build android || touch

package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/layout"
	"gehoer/internal/look"
)

// homePart and exercisePart are parts of those screens the layout tool can
// move: none on a phone's exercise screen.
const homePart, exercisePart = "logo", ""

// The parts of the golden table (layouttable_test.go) only a phone has.

// statusRow is the Mac's: a phone has chips in its place (exerciseOwn).
func (tb *table) statusRow() {}

// header writes down the panel along the top, as the exercise and as the
// menu pages have it, and the room under it.
func (tb *table) header() {
	c, style := tb.g.Canvas(), commons.HeaderOf(tb.g.Screen)
	h := layout.LayHeader(c, style, false)
	tb.head("header", h)
	tb.head("header with the direction", layout.LayHeader(c, style, true))
	tb.head("menu's header", layout.LayMenuHeader(c, style))
	tb.rect("menu's room", tb.g.PageRoom())
	tb.nums("title's size", h.TitleSize)
	tb.rect("back", tb.g.BackButton().Rect)
}

func (tb *table) head(name string, h layout.Header) {
	tb.rect(name+", panel", h.Panel)
	tb.nums(name+", corners", h.Corners[:]...)
	tb.rect(name+", back", h.Back.Rect)
	tb.nums(name+", back's corners", h.Back.Corners[:]...)
	tb.rect(name+", stars", h.Stars.Rect)
	tb.nums(name+", stars' corners", h.Stars.Corners[:]...)
	tb.nums(name+", title", h.TitleX, h.TitleY)
}

// exerciseOwn writes down the panels, and the chips in the header.
func (tb *table) exerciseOwn() {
	g := tb.g
	l := g.phoneLayoutNow()
	tb.rect("staff", l.Staff)
	tb.nums("staff's end moved", l.StaffSnap)
	tb.rect("panel", l.Panel)
	tb.rect("answers", l.Answers)
	tb.rect("feedback's room", l.Feed)
	tb.nums("columns", float32(l.AnswerCols))
	tb.rect("dock", l.Dock)
	tb.nums("dock's corners", l.DockCorners[:]...)
	tb.rect("piano's room", l.Piano)
	tb.nums("piano's back", l.PianoTop)
	for _, b := range []struct {
		name string
		c    look.Corners
	}{
		{"replay", l.Replay.Corners},
		{"next", l.Next.Corners},
		{"mode", l.Mode.Corners},
	} {
		tb.nums(b.name+"'s corners", b.c[:]...)
	}

	hd := g.headerNow(g.mode == modeFree)
	star := g.starChipRect(hd.Stars)
	score, size := g.scoreChip(star)
	tb.rect("stars' chip", star)
	tb.rect("score's chip", score)
	tb.nums("score's size", size)
	tb.rect("hearts' chip", g.heartsChipRect(score))
	tb.rect("progress chip", g.progressChipRect(hd))
	tb.rect("tally's chip", g.tallyChipRect(hd))
	tb.nums("chips begin", g.chipsLeft(hd))
	p := g.titlePlace(g.exerciseTitle(), hd)
	tb.nums("title", p.x, p.mid, p.size, p.bubbleX, p.pipsX, p.pipR)
}
