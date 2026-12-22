//go:build !android && !touch

package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/menus"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The Mac's status sizes, shared with the home screen's row
// (internal/menus): every glyph, every number and every gap the same.
const (
	macGlyph  = menus.MacGlyph  // the radius of every glyph
	macDigits = menus.MacDigits // every number: a minor ninth, 29.7
	macGap    = menus.MacGap    // the gap: a whole tone more, 33.3
)

// editButton is the pencil at the start of the status row in free
// practice: lit, a click on an answer switches it on or off, as a right
// click does.
func (g *Game) editButton() control.Button {
	if g.mode != modeFree {
		return control.Button{}
	}
	// the pencil is the row's first
	return control.Button{Rect: pencilRect(g.macStatusLeft(),
		g.macStatusMid())}
}

// pencilRect is what a click on the pencil may hit, when the pencil
// begins at x with its middle at cy: a little more than is drawn.
func pencilRect(x, cy float32) rl.Rectangle {
	const side = 2*macGlyph + 16
	return rl.NewRectangle(x-8, cy-side/2, side, side)
}

// The exercise screen's parts as the Mac draws them; exercise_touch.go has
// the same functions for the phone, and drawExercise calls them.

// drawExerciseFrame: the back button is drawn with the title
// (escButton). While the layout is arranged, the flash spot is shown
// with a word as large as the largest.
func (g *Game) drawExerciseFrame(now float64) {
	if !Arranging {
		return
	}
	x, y, _ := g.flashSpot()
	slot := func(p effects.Popup) bool { return p.Slot }
	if !slices.ContainsFunc(g.stage.Popups, slot) {
		faint := look.Muted
		faint.A = 90
		f := g.TitleFont
		g.TextIn(f, "Strålande!", x-g.InkLeft(f, "Strålande!", 56),
			y-g.CapOffsetIn(f, 56), 56, faint)
	}
}

// exerciseHead is the exercise's title, and where and how large it is
// written.
type exerciseHead struct {
	headTitle              string
	headX, headY, headSize float32
}

// escUnder is the Mac's small back button, a little under a title whose
// capitals are capH high, its left edge at the margin.
func escUnder(capH float32) rl.Rectangle {
	// the air over it, and a third over the octave of that: 40.3
	const gap, h = 16, 16 * look.MajorTenth
	return rl.NewRectangle(look.Margin, look.Margin+capH+gap, 90, h)
}

// settleHead places the title of the exercise and, on every screen that has
// one, the small back button under the title, for the frame now to be drawn
// and the presses of the next.
func (g *Game) settleHead() {
	g.esc = rl.Rectangle{}
	switch {
	case g.Screen == commons.ScreenExercise:
		h := &g.exerciseHead
		h.headTitle = g.exerciseTitle()
		h.headX, h.headY, h.headSize = g.titlePlace(h.headTitle)
		g.esc = escUnder(g.CapHeight(g.TitleFont, h.headSize))
	case headerOf(g.Screen) == menuPageHeader,
		// a group's own home is a page as the others
		g.Screen == commons.ScreenHome &&
			(g.HomeGroup >= 0 || g.AtPerformance):
		g.esc = escUnder(g.CapHeight(g.TitleFont, macMenuTitle))
	}
}

// lessonTitle is the lesson's title, with its program and number in front.
func (g *Game) lessonTitle() string {
	if g.program < 0 {
		return g.lesson.Title
	}
	return fmt.Sprintf("%s %d: %s", g.Programs[g.program].Title,
		g.lessonNo+1, g.lesson.Title)
}

// styleLabel names the mode button; a press goes on to the next.
func (g *Game) styleLabel() string { return drill.StyleNames[g.style] }

// titlePlace is where the title is written, and how large: up in the
// corner, stepping down until it ends short of the status at the right.
func (g *Game) titlePlace(title string) (x, y, size float32) {
	f := g.TitleFont
	x = look.Margin
	room := look.ScreenWidth - look.Margin - x
	if g.mode != modeListen {
		room = g.macStatusLeft() - x - look.Pad
	}
	// «Lytt» before the title, listening
	bubble := func(size float32) float32 {
		if g.mode != modeListen {
			return 0
		}
		return g.listenBubbleWidth(f, size)
	}
	size = macExerciseTitle
	for size > 20 && bubble(size)+g.WidthIn(f, title, size) > room {
		size--
	}
	return x + bubble(size), macTitleY(f, size, look.TextScale()), size
}

// titleMid is the middle of the title, where a new level's sparks fly
// from.
func (g *Game) titleMid() rl.Vector2 {
	title := g.exerciseTitle()
	x, y, size := g.titlePlace(title)
	return rl.NewVector2(x+g.WidthIn(g.TitleFont, title, size)/2,
		y+size*look.TextScale()/2)
}

// drawExerciseHead draws the title up in the corner, where the back button
// was, and the status at the right.
func (g *Game) drawExerciseHead(now float64) {
	titleFont := g.TitleFont
	title, left, y, size := g.headTitle, g.headX, g.headY, g.headSize
	if g.mode == modeListen {
		g.listenBubble(look.Margin, y, titleFont, size)
	}
	// the block the layout tool moves: the title, and the room of a line
	// under it
	block := rl.NewRectangle(left, y, g.WidthIn(titleFont, title, size),
		size*look.TextScale()+titleGap+subtitleSize*look.TextScale())
	translated(moved("tittel", block), func() {
		ls, ink := g.levelTitle(size, look.Ink)
		tw := g.WidthIn(titleFont, title, size)
		g.TextIn(titleFont, title,
			left-(g.WidthIn(titleFont, title, ls)-tw)/2,
			y+(size-ls)*look.TextScale()/2, ls, ink)
		// the back button keeps to the margin, under the bubble
		g.drawEsc()
	})
	if g.mode != modeListen {
		g.drawMacStatus(now)
	}
}

// feedbackSpot is over the staff, where the flashes are: the piano is
// under it.
func (g *Game) feedbackSpot() (x, y float32) {
	_, fy, _ := g.flashSpot()
	x, _ = g.staffCentre()
	return x, fy - g.CapOffset(26)
}

// drawTimer shows the time left as a bar.
func (g *Game) drawTimer(now float64) { g.drawTimeBar(now) }

// drawTimeBar shows the clock on the Mac, where there is no panel: as the
// bottom edge of the window itself, as on the phone it is the panel's.
func (g *Game) drawTimeBar(now float64) {
	if g.mode != modeBlitz {
		return
	}
	left, c := g.timeLeft(now)
	const h = 12
	y := look.ScreenHeight - h
	rl.DrawRectangleRec(rl.NewRectangle(0, y, look.ScreenWidth, h),
		look.Shade(look.Background, 0.94))
	if left > 0 {
		w := look.ScreenWidth * float32(left)
		rl.DrawRectangleRec(rl.NewRectangle(0, y, w, h), c)
	}
}

// translated draws what draw draws moved by d (the layout tool's moves).
func translated(d rl.Vector2, draw func()) {
	if d.X == 0 && d.Y == 0 {
		draw()
		return
	}
	rl.DrawRenderBatchActive()
	rl.PushMatrix()
	rl.Translatef(d.X, d.Y, 0)
	draw()
	rl.DrawRenderBatchActive()
	rl.PopMatrix()
}

// The Mac's status row on the exercise screen; its sizes are in mac.go.

type macItem struct {
	w    float32
	draw func(x, cy float32)
}

// macStatus is what stands in the row, left to right.
func (g *Game) macStatus(now float64) []macItem {
	const r = macGlyph
	ts := look.TextScale()
	num := func(s string, x, cy, f float32, ink rl.Color) {
		g.Digits(s, x, cy-macDigits*f*ts/2, macDigits*f, ink)
	}
	// a thin bar under a number: how far it has come
	bar := func(x, w, cy, share float32, c rl.Color) {
		y := cy + macDigits*ts/2 + 8
		rl.DrawRectangleRounded(rl.NewRectangle(x, y, w, 5), 1, 4,
			look.Shade(look.ButtonFill, 0.92))
		if share > 0 {
			dw := max(5, w*min(1, share))
			rl.DrawRectangleRounded(rl.NewRectangle(x, y, dw, 5),
				1, 4, c)
		}
	}
	var items []macItem
	session := g.mode == modeReview || g.lesson.Questions > 0
	if g.mode == modeBlitz {
		// a ball fills its circle, a heart does not: a little smaller,
		// so they look the same
		pips := func(x, cy float32) { g.drawLevelPips(x, cy, r*0.86) }
		hearts := func(x, cy float32) { g.drawHearts(x, cy, r, now) }
		items = append(items,
			macItem{rightPerLevel*3*r*0.86 - r*0.86, pips},
			macItem{maxLives*(2*r+10) - 10, hearts})
	} else if n := g.sessionSize(); session && n > 0 {
		done := g.sessionAnswered()
		left := fmt.Sprint(n - done)
		// the glyph: two cards, one behind the other
		cw, ch := float32(r), float32(1.36*r)
		w := cw + 5 + 12 + g.WidthIn(g.DigitFont, left, macDigits)
		items = append(items, macItem{w, func(x, cy float32) {
			gy := cy - ch/2
			menus.DrawCardStack(x, gy, cw, ch, 1)
			num(left, x+cw+5+12, cy, 1, look.Ink)
			bar(x, w, cy, float32(done)/float32(n),
				look.Blue)
		}})
	} else if g.mode == modeFree {
		// the pencil, a glyph to press as the gear on the home
		// screen: blue under the pointer and while editing
		items = append(items, macItem{2 * r, func(x, cy float32) {
			ink := look.Ink
			over := rl.CheckCollisionPointRec(look.MousePos(),
				pencilRect(x, cy))
			if g.editing || over {
				ink = look.Blue
			}
			drawPencil(x+r, cy, 2*r*1.1, ink)
		}})
		// a ball fills its circle: a little smaller, as the level's
		// pips
		tw := g.tallyWidth(r*0.86, macDigits)
		items = append(items, macItem{tw, func(x, cy float32) {
			g.drawTally(x, cy, r*0.86, macDigits)
		}})
	}
	// the score: the note, whose flags are the combo, the number rolling up
	best := fmt.Sprint(max(g.juice.Score, 0))
	sw := 2*r + 12 + g.WidthIn(g.DigitFont, best, macDigits)
	// room for the box kept always, so nothing moves when it comes
	const padX, padY = 12, 3 // no higher than the row
	items = append(items, macItem{sw + 2*padX, func(x, cy float32) {
		x += padX
		shown := fmt.Sprint(g.shownScore())
		// the number never grows nor changes colour, as on the phone
		const f = float32(1)
		note, beat := g.scoreNote(now)
		// from ×2 a box in the combo's metal round note and number, as
		// on the phone
		bh := macDigits*ts + 2*padY
		base := rl.NewRectangle(x-padX, cy-bh/2, sw+2*padX, bh)
		if _, metal := g.comboFace(); metal {
			beat = 1 // struck in metal: part of it, still
			// of metal: as far from its edge to the ink over and
			// under the note as to the sides (measured to the ink)
			const m = 9
			nl, nr := noteInk(note.Flags)
			top, bottom := noteInkV(note.Flags)
			dl, dr := g.digitInk(shown, macDigits)
			w := (nr-nl)*r + scoreGap*ts + dr - dl + 2*m*ts
			h := (bottom-top)*r + 2*m*ts
			mid := base.X + base.Width/2
			base = rl.NewRectangle(mid-w/2, cy-h/2, w, h)
		}
		// the corners of the Mac's buttons, not softer (Sak 161)
		const k = 0.25 * look.ButtonH / 2
		round := look.Corners{k, k, k, k}
		// the box stands still; only the number and the note beat
		fill := g.drawComboBox(base, base, round, &note, false)
		// set by their ink, as on the phone (scoreLayout)
		noteX, numX := g.scoreLayout(base, r, shown, macDigits*f,
			note.Flags)
		material.DrawSugar(noteX, noteMid(cy, r, note.Flags), r*beat,
			note, rl.White)
		ink := look.Ink
		g.scoreDigits(shown, numX, g.DigitsTop(cy, macDigits*f),
			macDigits*f, ink, fill != look.KeyFill)
		// no bar under it for the way to the record, as on the phone
	}})
	// the stars
	stars := fmt.Sprint(g.Progress.Stars)
	items = append(items, macItem{g.macStarsWidth(), func(x, cy float32) {
		f := effects.Swell(now-g.juice.starLandAt, 0.16)
		material.DrawStarOf(x+r, cy, r*f, g.Progress.Stars)
		num(stars, x+2*r+12, cy, 1, look.Ink)
	}})
	return items
}

// macStatusLeft is where the status row begins, for the title to end
// short of.
func (g *Game) macStatusLeft() float32 {
	w := float32(0)
	items := g.macStatus(look.Seconds())
	for _, it := range items {
		w += it.w
	}
	w += macGap * float32(len(items)-1)
	return macStatusRight() - w
}

// drawMacStatus draws the status row, its middle level with the middle of
// the title's capitals.
func (g *Game) drawMacStatus(now float64) {
	x, cy := g.macStatusLeft(), g.macStatusMid()
	// known to the layout tool as it lies before the move
	n := nudges["mac/status"]
	moved("status", rl.NewRectangle(x-n.X, cy-n.Y-24,
		macStatusRight()-x, 48))
	for _, it := range g.macStatus(now) {
		it.draw(x, cy)
		x += it.w + macGap
	}
}
