package game

import (
	"fmt"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The parts of the Mac's game screen, each movable in the layout tool
// (go run ./cmd/layouttool mac): where they stand is worked out here, once,
// and drawn and clicked from the same place.

// macStaff is the room of the staff with its notes, high and low, on the
// Mac: centred, from staffBlockTop to staffBlockBottom.
func (g *Game) macStaff() rl.Rectangle {
	w := g.staffWidth()
	y, _, _ := g.macMiddle()
	if g.screen == screenKeySig || g.circle() {
		// faste forteikn and the circle's lessons (Sak 226): the
		// staff on the left, the circle beside it
		return rl.NewRectangle(look.Margin, y, w, g.macBlock())
	}
	return nudged("notelinjer", rl.NewRectangle((look.ScreenWidth-w)/2, y, w, g.macBlock()))
}

// macBlock is the height of the staff's room; in a circle lesson the
// circle stands beside the staff, and both have all the height over
// the piano (the staff in its middle, drawStaffBlock).
func (g *Game) macBlock() float32 {
	if !g.circle() {
		return staffBlockBottom - staffBlockTop
	}
	top, pianoH, answersTop := g.macMiddle()
	room := look.ReadDial("mac.piano.luft", 24, 6, 60)
	return answersTop - 2*room - pianoH - top
}

// macMiddle lays out what stands between the title and the control
// buttons: the staff, the piano and the answers, one under the other with
// the same room between, the whole kept together in the middle of the
// room there is. The flashes are written in the staff's own room above
// its lines, as on the phone lying down, so it may stand right under the
// title. When the answers take so many rows that it does not all fit,
// the piano gives way. It gives the staff's top, the piano's height, and
// where the answers begin.
func (g *Game) macMiddle() (staffTop, pianoH, answersTop float32) {
	ts := look.TextScale()
	top := macTitleY(g.TitleFont, macExerciseTitle) + macExerciseTitle*ts + 8 + 20*ts + 8 // under the title and its line
	bottom := float32(macControlsY - buttonGap)
	cols := g.macColumns()
	rows := float32((len(g.lesson.Choices) + cols - 1) / cols)
	answersH := rows*buttonH + (rows-1)*buttonGap
	block := float32(staffBlockBottom - staffBlockTop)
	room := look.ReadDial("mac.piano.luft", 24, 6, 60)
	full := look.ReadDial("mac.piano.høgd", 190, 60, 300)
	if g.circle() {
		// the circle is staff and answers in one: no rows under the
		// piano, which stands on the control buttons' gap
		return top, 150, bottom + room
	}
	rest := bottom - top - block - 2*room - answersH // what the piano may have
	pianoH = min(full, max(60, rest))
	staffTop = top + max(0, (rest-pianoH)/2) // what is over, shared above and below
	answersTop = staffTop + block + room + pianoH + room
	return
}

// Union is the smallest rectangle round all of rs.
func Union(rs ...rl.Rectangle) rl.Rectangle {
	if len(rs) == 0 {
		return rl.Rectangle{}
	}
	x0, y0, x1, y1 := rs[0].X, rs[0].Y, rs[0].X+rs[0].Width, rs[0].Y+rs[0].Height
	for _, r := range rs[1:] {
		x0, y0 = min(x0, r.X), min(y0, r.Y)
		x1, y1 = max(x1, r.X+r.Width), max(y1, r.Y+r.Height)
	}
	return rl.NewRectangle(x0, y0, x1-x0, y1-y0)
}

// macControlsY is the top of the row of control buttons on the Mac, at the
// foot of the window, above the clock along its bottom edge.
const macControlsY = ScreenHeightMac - 12 - 22 - buttonH

// ScreenHeightMac is the height of the Mac's canvas.
const ScreenHeightMac = 800

// macAnswersTop is where the answers begin: under the piano at its full
// height when there is room, and higher, with the piano lower, when three
// rows of answers have to fit above the control buttons.
func (g *Game) macAnswersTop() float32 {
	_, _, a := g.macMiddle()
	return a
}

// The Mac's home screen has the same row as the game, with no bubbles, on
// the name's row, at the right: the gear, the streak (the flame, the
// days, the day's goal as a glow behind it), the stars.

// macHomeMid is the middle of that row: the staff's middle line, the H
// line, where the glyphs and numbers have their middles.
func (g *core) macHomeMid() float32 {
	_, nameTop := g.homeHeader()
	return nameTop + g.GehorAbove(GehorSize()) - 2*g.GehorSpace(GehorSize())
}

// macHomeRow is where the row's parts begin, left to right: the gear,
// first, nearest the name's staff (Sak 230), the streak, the stars,
// whose number ends at the margin.
func (g *core) macHomeRow() (gear, streak, stars float32) {
	const r = macGlyph
	p := g.progress
	part := func(n int) float32 {
		return 2*r + 12 + g.WidthIn(g.DigitFont, fmt.Sprint(n),
			macDigits)
	}
	stars = look.ScreenWidth - look.Margin - part(p.Stars)
	streak = stars - macGap - part(p.StreakDays)
	gear = streak - macGap - 2*r
	return
}

// macGearRect is the gear's place at the left end of the row: what is
// clicked.
func (g *core) macGearRect() rl.Rectangle {
	const r = macGlyph
	side := float32(2*r + 16)
	x, _, _ := g.macHomeRow()
	return rl.NewRectangle(x-8, g.macHomeMid()-side/2, side, side)
}

func (g *core) drawMacHomeStatus() {
	p := g.progress
	p.RollDay()
	const r = macGlyph
	ts := look.TextScale()
	cy := g.macHomeMid()
	num := func(s string, x float32, ink rl.Color) { g.Digits(s, x, cy-macDigits*ts/2, macDigits, ink) }

	gear := g.macGearRect()
	_, x, starsX := g.macHomeRow()

	// the stars
	stars := fmt.Sprint(g.progress.Stars)
	drawStarOf(starsX+r, cy, r, p.Stars)
	num(stars, starsX+2*r+12, look.Ink)

	// the streak, from x
	days := fmt.Sprint(p.StreakDays)
	// the day's goal: a glow behind the flame in the flame's own colours,
	// the stronger the nearer the goal, full when it is reached
	if done := float32(min(p.GoalDone, dailyGoal)) / dailyGoal; done > 0 {
		glow := look.Mix(colFlame, colFlameCore, 0.5)
		clear := glow
		glow.A, clear.A = uint8(150*done), 0
		rl.DrawCircleGradient(int32(x+r), int32(cy), 2.4*r, glow, clear)
	}
	material.DrawSugar(x+r, cy, r, material.SugarKey{Colour: colFlame, Filled: p.PlayedToday(), Flame: true}, rl.White)
	if p.PlayedToday() {
		material.DrawSugar(x+r, cy, r, material.SugarKey{Colour: colFlameCore, Filled: true, Flame: true, Core: true}, rl.White)
	}
	ink := look.Ink
	num(days, x+2*r+12, ink)

	// the gear: a glyph to press, blue under the pointer
	// in the name's satin metal (satin.go) when at rest
	key := material.SugarKey{Filled: true, Gear: true, Satin: material.HomeMetal}
	if rl.CheckCollisionPointRec(look.MousePos(), gear) {
		key = material.SugarKey{Colour: look.Blue, Filled: true, Gear: true}
	}
	material.DrawSugar(gear.X+gear.Width/2, cy, float32(r), key, rl.White)
}

// macHomeStatusLeft is where the home screen's status row begins.
func (g *core) macHomeStatusLeft() float32 {
	if newerAvailable() {
		return g.newerButton().Rect.X // the newer version's button ends the row
	}
	return g.macStatusRowLeft()
}

// macStatusRowLeft is the left end of the row: the gear's.
func (g *core) macStatusRowLeft() float32 {
	x, _, _ := g.macHomeRow()
	return x
}

// The Mac's status: one row on the title's row, at the right, with no
// boxes; every glyph (the level's balls, the lives, the note of the score,
// the cards of a lesson, the star) the same size, every number the same
// size, the same gap between them all.
const (
	macGlyph  = 14                         // the radius of every glyph
	macDigits = macGlyph * look.MinorNinth // every number: a minor ninth, 29.7
	macGap    = macDigits * look.WholeTone // the gap: a whole tone more, 33.3
)

// macEditRect is where the pencil of free practice was last drawn (editButton).
var macEditRect rl.Rectangle

// macStarPos is where the star of the status was last drawn: where won stars fly.
var macStarPos rl.Vector2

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
		rl.DrawRectangleRounded(rl.NewRectangle(x, y, w, 5), 1, 4, look.Shade(look.ButtonFill, 0.92))
		if share > 0 {
			rl.DrawRectangleRounded(rl.NewRectangle(x, y, max(5, w*min(1, share)), 5), 1, 4, c)
		}
	}
	var items []macItem
	if g.mode == modeBlitz {
		items = append(items,
			// a ball fills its circle, a heart does not: a little smaller, so they look the same
			macItem{rightPerLevel*3*r*0.86 - r*0.86, func(x, cy float32) { g.drawLevelPips(x, cy, r*0.86) }},
			macItem{maxLives*(2*r+10) - 10, func(x, cy float32) { g.drawHearts(x, cy, r, now) }})
	} else if n := g.sessionSize(); (g.mode == modeReview || g.lesson.Questions > 0) && n > 0 {
		left := fmt.Sprint(n - len(g.results))
		cw, ch := float32(r), float32(1.36*r) // the glyph: two cards, one behind the other
		w := cw + 5 + 12 + g.WidthIn(g.DigitFont, left, macDigits)
		items = append(items, macItem{w, func(x, cy float32) {
			gy := cy - ch/2
			drawCardStack(x, gy, cw, ch, 1)
			num(left, x+cw+5+12, cy, 1, look.Ink)
			bar(x, w, cy, float32(len(g.results))/float32(n), look.Blue)
		}})
	} else if g.mode == modeFree {
		// the pencil, a glyph to press as the gear on the home screen: blue
		// under the pointer and while editing
		items = append(items, macItem{2 * r, func(x, cy float32) {
			side := float32(2*r + 16)
			macEditRect = rl.NewRectangle(x-8, cy-side/2, side, side)
			ink := look.Ink
			if g.editing || rl.CheckCollisionPointRec(look.MousePos(), macEditRect) {
				ink = look.Blue
			}
			drawPencil(x+r, cy, 2*r*1.1, ink)
		}})
		// a ball fills its circle: a little smaller, as the level's pips
		items = append(items, macItem{g.tallyWidth(r*0.86, macDigits), func(x, cy float32) {
			g.drawTally(x, cy, r*0.86, macDigits)
		}})
	}
	// the score: the note, whose flags are the combo, the number rolling up
	best := fmt.Sprint(max(g.juice.score, 0))
	sw := 2*r + 12 + g.WidthIn(g.DigitFont, best, macDigits)
	// room for the box kept always, so nothing moves when it comes
	const padX, padY = 12, 3 // no higher than the row
	items = append(items, macItem{sw + 2*padX, func(x, cy float32) {
		x += padX
		// once a frame: it rolls up as it is drawn
		shown := fmt.Sprint(g.rollScore())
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
		const k = 0.25 * buttonH / 2
		round := look.Corners{k, k, k, k}
		// the box stands still; only the number and the note beat
		fill := g.drawComboBox(base, base, round, &note, now,
			false)
		// set by their ink, as on the phone (scoreLayout)
		noteX, numX := g.scoreLayout(base, r, shown, macDigits*f,
			note.Flags)
		material.DrawSugar(noteX, noteMid(cy, r, note.Flags), r*beat, note,
			rl.White)
		ink := look.Ink
		g.scoreDigits(shown, numX, g.digitsTop(cy, macDigits*f),
			macDigits*f, ink, fill != look.KeyFill)
		// no bar under it for the way to the record, as on the phone
	}})
	// the stars
	stars := fmt.Sprint(g.progress.Stars)
	items = append(items, macItem{2*r + 12 + g.WidthIn(g.DigitFont, stars, macDigits), func(x, cy float32) {
		f := swell(now-g.juice.starLandAt, 0.16)
		macStarPos = rl.NewVector2(x+r, cy)
		drawStarOf(x+r, cy, r*f, g.progress.Stars)
		num(stars, x+2*r+12, cy, 1, look.Ink)
	}})
	return items
}

// macStatusLeft is where the status row begins, for the title to end short of.
func (g *Game) macStatusLeft() float32 {
	w := float32(0)
	items := g.macStatus(look.Seconds())
	for _, it := range items {
		w += it.w
	}
	w += macGap * float32(len(items)-1)
	return look.ScreenWidth - look.Margin - w + nudges["mac/status"].X
}

// drawMacStatus draws the status row, its middle level with the middle of
// the title's capitals.
func (g *Game) drawMacStatus(now float64) {
	cy := look.Margin + g.CapHeight(g.TitleFont, macExerciseTitle)/2
	x := g.macStatusLeft()
	d := moved("status", rl.NewRectangle(x-nudges["mac/status"].X, cy-24, look.ScreenWidth-look.Margin-x+nudges["mac/status"].X, 48))
	cy += d.Y
	for _, it := range g.macStatus(now) {
		it.draw(x, cy)
		x += it.w + macGap
	}
}
