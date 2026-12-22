//go:build android || touch

package game

import "gehoer/internal/look"

// homePart and exercisePart are parts of those screens the layout tool can
// move: none on a phone's exercise screen.
const homePart, exercisePart = "logo", ""

// The parts of the golden table (layouttable_test.go) only a phone has.

// header writes down the panel along the top, as the exercise and as the
// menu pages have it, and the room under it.
func (tb *table) header() {
	c, style := canvasNow(), headerOf(tb.g.Screen)
	h := layHeader(c, style, false)
	tb.head("header", h)
	tb.head("header with the direction", layHeader(c, style, true))
	tb.head("menu's header", layMenuHeader(c, style))
	tb.rect("menu's room", menuArea())
	tb.nums("title's size", h.titleSize)
	tb.rect("back", backButton.Rect)
}

func (tb *table) head(name string, h headerLayout) {
	tb.rect(name+", panel", h.panel)
	tb.nums(name+", corners", h.corners[:]...)
	tb.rect(name+", back", h.back.Rect)
	tb.nums(name+", back's corners", h.back.Corners[:]...)
	tb.rect(name+", stars", h.stars.Rect)
	tb.nums(name+", stars' corners", h.stars.Corners[:]...)
	tb.nums(name+", title", h.titleX, h.titleY)
}

// exerciseOwn writes down the panels, and the chips in the header.
func (tb *table) exerciseOwn() {
	g := tb.g
	l := g.phoneLayoutNow()
	tb.rect("staff", l.staff)
	tb.nums("staff's end moved", l.staffSnap)
	tb.rect("panel", l.panel)
	tb.rect("answers", l.answers)
	tb.rect("feedback's room", l.feed)
	tb.nums("columns", float32(l.answerCols))
	tb.rect("dock", l.dock)
	tb.nums("dock's corners", l.dockCorners[:]...)
	tb.rect("piano's room", l.piano)
	tb.nums("piano's back", l.pianoTop)
	for _, b := range []struct {
		name string
		c    look.Corners
	}{
		{"replay", l.replay.Corners},
		{"next", l.next.Corners},
		{"mode", l.mode.Corners},
	} {
		tb.nums(b.name+"'s corners", b.c[:]...)
	}

	hd := headerNow(g.mode == modeFree)
	star := g.starChipRect(hd.stars)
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
