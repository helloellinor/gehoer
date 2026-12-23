//go:build !android && !touch

package game

import (
	"fmt"
	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/menus"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The Mac's status row on the exercise screen, in the title's line at the
// right: how far the run has come, the score and the stars. On a phone they
// are chips in the header (exercise_touch.go).
//
// The row is laid out once a frame (layStatus), after everything has moved.
// The title is set to end short of it, the pencil is pressed where it
// stands in it, and drawing goes through it from left to right.

// The sizes, shared with the home screen's row (internal/menus): every
// glyph, every number and every gap the same.
const (
	macGlyph  = menus.MacGlyph  // the radius of every glyph
	macDigits = menus.MacDigits // every number: a minor ninth, 29.7
	macGap    = menus.MacGap    // the gap: a whole tone more, 33.3

	// a ball fills its circle, a heart does not: a little smaller, so
	// they look the same
	macBall = macGlyph * 0.86
	// the cards still to come, one behind the other
	macCardW, macCardH = macGlyph, 1.36 * macGlyph
	// the air on each side of the score, for the combo's box. It is kept
	// always, so nothing moves when the box comes
	macScorePad = 12
)

// statusKind is a kind of part in the status row.
type statusKind int

const (
	statusPips   statusKind = iota // Spel: the level's right answers
	statusHearts                   // Spel: the lives
	statusCards                    // the questions left of a session
	statusPencil                   // free practice: editing the answers
	statusTally                    // free practice: right and wrong
	statusScore                    // the points and the combo
	statusStars                    // the stars won
)

// statusItem is a part of the row: what it is, and how wide.
type statusItem struct {
	kind statusKind
	w    float32
}

// statusRow is what stands in the row, left to right, and where it begins.
// It has room for the longest there is, so nothing is made for it.
type statusRow struct {
	items [4]statusItem
	n     int // how many of items there are
	left  float32
}

// add puts a part at the right end of the row.
func (r *statusRow) add(kind statusKind, w float32) {
	r.items[r.n] = statusItem{kind, w}
	r.n++
}

// shown are the parts there are.
func (r *statusRow) shown() []statusItem { return r.items[:r.n] }

// layStatus lays the row out for the frame now to be drawn.
func (g *Game) layStatus() {
	const r = macGlyph
	row := statusRow{}
	switch n := g.sessionSize(); {
	case g.mode == modeBlitz:
		row.add(statusPips, run.RightPerLevel*3*macBall-macBall)
		row.add(statusHearts, run.MaxLives*(2*r+10)-10)
	case n > 0:
		left := fmt.Sprint(n - g.sessionAnswered())
		row.add(statusCards, macCardW+5+12+
			g.WidthIn(g.DigitFont, left, macDigits))
	case g.mode == modeFree:
		row.add(statusPencil, 2*r)
		row.add(statusTally, g.tallyWidth(macBall, macDigits))
	}
	// as wide as the score is to be, not as it is on its way up
	score := fmt.Sprint(max(g.juice.Score, 0))
	row.add(statusScore, 2*r+12+
		g.WidthIn(g.DigitFont, score, macDigits)+2*macScorePad)
	row.add(statusStars, g.macStarsWidth())

	w := float32(0)
	for _, it := range row.shown() {
		w += it.w
	}
	w += macGap * float32(row.n-1)
	row.left = macStatusRight() - w
	g.status = row
}

// drawStatus draws the row, its middle level with the middle of the
// title's capitals.
func (g *Game) drawStatus(now float64) {
	x, cy := g.status.left, g.macStatusMid()
	// known to the layout tool as it lies before the move
	n := nudges["mac/status"]
	moved("status", rl.NewRectangle(x-n.X, cy-n.Y-24,
		macStatusRight()-x, 48))
	for _, it := range g.status.shown() {
		g.drawStatusItem(it, x, cy, now)
		x += it.w + macGap
	}
}

// drawStatusItem draws one part of the row from x, its middle at cy.
func (g *Game) drawStatusItem(it statusItem, x, cy float32, now float64) {
	const r = macGlyph
	switch it.kind {
	case statusPips:
		g.drawLevelPips(x, cy, macBall)
	case statusHearts:
		g.drawHearts(x, cy, r, now)
	case statusCards:
		g.drawStatusCards(x, cy, it.w)
	case statusPencil:
		// a glyph to press, as the gear on the home screen: blue under
		// the pointer and while editing
		ink := look.Ink
		if g.editing || rl.CheckCollisionPointRec(look.MousePos(),
			pencilRect(x, cy)) {
			ink = look.Blue
		}
		drawPencil(x+r, cy, 2*r*1.1, ink)
	case statusTally:
		g.drawTally(x, cy, macBall, macDigits)
	case statusScore:
		g.drawStatusScore(x, cy, it.w, now)
	case statusStars:
		f := effects.Swell(now-g.juice.starLandAt, 0.16)
		material.DrawStarOf(x+r, cy, r*f, g.Progress.Stars)
		g.statusNumber(g.Progress.Stars, x+2*r+12, cy)
	}
}

// statusNumber writes a number of the row from x, its middle at cy.
func (g *Game) statusNumber(n int, x, cy float32) {
	g.Digits(fmt.Sprint(n), x, cy-macDigits*look.TextScale()/2, macDigits,
		look.Ink)
}

// drawStatusCards draws the questions left of a session, w wide: a stack
// of cards, the number, and under them a thin bar for how far it has come.
func (g *Game) drawStatusCards(x, cy, w float32) {
	n, done := g.sessionSize(), g.sessionAnswered()
	menus.DrawCardStack(x, cy-macCardH/2, macCardW, macCardH, 1)
	g.statusNumber(n-done, x+macCardW+5+12, cy)

	y := cy + macDigits*look.TextScale()/2 + 8
	bar := func(w float32, c rl.Color) {
		rl.DrawRectangleRounded(rl.NewRectangle(x, y, w, 5), 1, 4, c)
	}
	bar(w, look.Shade(look.ButtonFill, 0.92))
	if share := float32(done) / float32(n); share > 0 {
		bar(max(5, w*min(1, share)), look.Blue)
	}
}

// drawStatusScore draws the score in the room w wide from x: the note,
// whose flags are the combo, and the number rolling up; from ×2 in a box
// of the combo's metal, as on the phone. The box stands still, and the
// number never grows nor changes colour: only the note beats.
func (g *Game) drawStatusScore(x, cy, w float32, now float64) {
	const r = macGlyph
	const padY = 3 // no higher than the row
	shown := fmt.Sprint(g.shownScore())
	note, beat := g.scoreNote(now)
	h := macDigits*look.TextScale() + 2*padY
	box := rl.NewRectangle(x, cy-h/2, w, h)
	if _, metal := g.comboFace(); metal {
		beat = 1 // struck in metal: part of it, still
		box = g.metalBox(shown, note.Flags, x+w/2, cy)
	}
	// the corners of the Mac's buttons, not softer (Sak 161)
	const k = 0.25 * look.ButtonH / 2
	fill := g.drawComboBox(box, box, look.Corners{k, k, k, k}, &note,
		false)
	// set by their ink, as on the phone (scoreLayout)
	noteX, numX := g.scoreLayout(box, r, shown, macDigits, note.Flags)
	material.DrawSugar(noteX, noteMid(cy, r, note.Flags), r*beat, note,
		rl.White)
	g.scoreDigits(shown, numX, g.DigitsTop(cy, macDigits), macDigits,
		look.Ink, fill != look.KeyFill)
	// no bar under it for the way to the record, as on the phone
}

// metalBox is the box of metal round the score s and a note with flags,
// its middle at (cx, cy): as far from its edge to the ink over and under
// the note as to the sides.
func (g *Game) metalBox(s string, flags int, cx, cy float32) rl.Rectangle {
	const r = macGlyph
	margin := 2 * 9 * look.TextScale()
	ink := noteInk(flags)
	left, right := g.digitInk(s, macDigits)
	w := (ink.right-ink.left)*r + scoreGap*look.TextScale() +
		right - left + margin
	h := (ink.bottom-ink.top)*r + margin
	return rl.NewRectangle(cx-w/2, cy-h/2, w, h)
}
