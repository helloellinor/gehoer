//go:build !android && !touch

package chips

import (
	"strconv"

	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/menus"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The Mac's row, in the title's line at the right: how far the run has
// come, the score and the stars.
//
// It is laid out once a frame (LayRow), after everything has moved. The
// title is set to end short of it, the pencil is pressed where it stands in
// it, and drawing goes through it from left to right.

// The sizes, shared with the home screen's row (internal/menus): every
// glyph, every number and every gap the same.
const (
	glyph  = menus.MacGlyph  // the radius of every glyph
	digits = menus.MacDigits // every number: a minor ninth, 29.7
	gap    = menus.MacGap    // the gap: a whole tone more, 33.3

	// a ball fills its circle, a heart does not: a little smaller, so
	// they look the same
	ball = glyph * 0.86
	// how wide the level's balls are: PipsWidth(ball), but a constant,
	// which Go works out exactly. Rounded as a float32 is, it moved the
	// whole row by a hair, and some edges changed their shade
	pipsWidth = run.RightPerLevel*3*ball - ball
	// the cards still to come, one behind the other
	cardW, cardH = glyph, 1.36 * glyph
	// the air on each side of the score, for the combo's box. It is kept
	// always, so nothing moves when the box comes
	scorePad = 12
)

// partKind is a kind of part in the row.
type partKind int

const (
	partPips   partKind = iota // Spel: the level's right answers
	partHearts                 // Spel: the lives
	partCards                  // the questions left of a session
	partPencil                 // free practice: editing the answers
	partTally                  // free practice: right and wrong
	partScore                  // the points and the combo
	partStars                  // the stars won
)

// Part is a part of the row: what it is, and how wide.
type Part struct {
	kind  partKind
	Width float32
}

// Row is what stands in the row, left to right, and where it begins. It has
// room for the longest there is, so nothing is made for it.
type Row struct {
	parts [4]Part
	n     int // how many of parts there are
	Left  float32
}

// add puts a part at the right end of the row.
func (r *Row) add(kind partKind, width float32) {
	r.parts[r.n] = Part{kind, width}
	r.n++
}

// Parts are the parts there are.
func (r *Row) Parts() []Part { return r.parts[:r.n] }

// LayRow lays out the row that ends at right.
func (v View) LayRow(right float32) Row {
	const r = glyph
	row := Row{}
	switch {
	case v.Blitz:
		row.add(partPips, pipsWidth)
		row.add(partHearts, heartsWidth(r))
	case v.Questions > 0:
		left := strconv.Itoa(v.Questions - v.Answered)
		row.add(partCards, cardW+5+12+
			v.WidthIn(v.DigitFont, left, digits))
	case v.Free:
		row.add(partPencil, 2*r)
		row.add(partTally, v.tallyWidth(ball, digits))
	}
	// as wide as the score is to be, not as it is on its way up
	score := strconv.Itoa(max(v.Score, 0))
	row.add(partScore, 2*r+12+
		v.WidthIn(v.DigitFont, score, digits)+2*scorePad)
	row.add(partStars, v.RowStarsWidth())

	w := float32(0)
	for _, p := range row.Parts() {
		w += p.Width
	}
	w += gap * float32(row.n-1)
	row.Left = right - w
	return row
}

// DrawRow draws the row, its middle at cy.
func (v View) DrawRow(row *Row, cy float32, now float64) {
	x := row.Left
	for _, p := range row.Parts() {
		v.drawPart(p, x, cy, now)
		x += p.Width + gap
	}
}

// drawPart draws one part of the row from x, its middle at cy.
func (v View) drawPart(p Part, x, cy float32, now float64) {
	const r = glyph
	switch p.kind {
	case partPips:
		v.DrawPips(x, cy, ball)
	case partHearts:
		v.drawHearts(x, cy, r, now)
	case partCards:
		v.drawCards(x, cy, p.Width)
	case partPencil:
		// a glyph to press, as the gear on the home screen: blue under
		// the pointer and while editing
		ink := look.Ink
		if v.Editing || rl.CheckCollisionPointRec(look.MousePos(),
			PencilRect(x, cy)) {
			ink = look.Blue
		}
		DrawPencil(x+r, cy, 2*r*1.1, ink)
	case partTally:
		v.drawTally(x, cy, ball, digits)
	case partScore:
		v.drawRowScore(x, cy, p.Width, now)
	case partStars:
		f := effects.Swell(now-v.Landed, 0.16)
		material.DrawStarOf(x+r, cy, r*f, v.Stars)
		v.rowNumber(v.Stars, x+2*r+12, cy)
	}
}

// PencilRect is what a click on the pencil may hit, when the pencil begins
// at x with its middle at cy: a little more than is drawn. The pencil is
// the row's first part, so x is Row.Left.
func PencilRect(x, cy float32) rl.Rectangle {
	const side = 2*glyph + 16
	return rl.NewRectangle(x-8, cy-side/2, side, side)
}

// rowNumber writes a number of the row from x, its middle at cy.
func (v View) rowNumber(n int, x, cy float32) {
	v.Digits(strconv.Itoa(n), x, cy-digits*look.TextScale()/2, digits,
		look.Ink)
}

// drawCards draws the questions left of a session, w wide: a stack of
// cards, the number, and under them a thin bar for how far it has come.
func (v View) drawCards(x, cy, w float32) {
	menus.DrawCardStack(x, cy-cardH/2, cardW, cardH, 1)
	v.rowNumber(v.Questions-v.Answered, x+cardW+5+12, cy)

	y := cy + digits*look.TextScale()/2 + 8
	bar := func(w float32, c rl.Color) {
		rl.DrawRectangleRounded(rl.NewRectangle(x, y, w, 5), 1, 4, c)
	}
	bar(w, look.Shade(look.ButtonFill, 0.92))
	share := float32(v.Answered) / float32(v.Questions)
	if share > 0 {
		bar(max(5, w*min(1, share)), look.Blue)
	}
}

// drawRowScore draws the score in the room w wide from x, from ×2 in a box
// of the combo's metal, as on the phone. The box stands still: only the
// note beats.
func (v View) drawRowScore(x, cy, w float32, now float64) {
	const padY = 3 // no higher than the row
	shown := strconv.Itoa(v.Shown)
	h := digits*look.TextScale() + 2*padY
	box := rl.NewRectangle(x, cy-h/2, w, h)
	if struck(v.Combo) {
		box = v.metalBox(shown, x+w/2, cy)
	}
	// the corners of the Mac's buttons, not softer (Sak 161)
	const k = 0.25 * look.ButtonH / 2
	round := look.Corners{k, k, k, k}
	v.warm(box, round)
	v.drawBox(box, round, false)
	v.drawScore(box, glyph, shown, digits, now)
}

// metalBox is the box of metal round the score s and its note, its middle
// at (cx, cy): as far from its edge to the ink over and under the note as
// to the sides.
func (v View) metalBox(s string, cx, cy float32) rl.Rectangle {
	const r = glyph
	margin := 2 * 9 * look.TextScale()
	ink := noteInk(flags(v.Combo))
	left, right := v.digitInk(s, digits)
	w := (ink.right-ink.left)*r + scoreGap*look.TextScale() +
		right - left + margin
	h := (ink.bottom-ink.top)*r + margin
	return rl.NewRectangle(cx-w/2, cy-h/2, w, h)
}
