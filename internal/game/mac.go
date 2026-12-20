package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/kit"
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
	if g.Screen == commons.ScreenKeySig || g.circle() {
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
	return nameTop + g.GehorAbove(kit.GehorSize()) - 2*g.GehorSpace(kit.GehorSize())
}

// macHomeRow is where the row's parts begin, left to right: the gear,
// first, nearest the name's staff (Sak 230), the streak, the stars,
// whose number ends at the margin.
func (g *core) macHomeRow() (gear, streak, stars float32) {
	const r = macGlyph
	p := g.Progress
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
	p := g.Progress
	p.RollDay()
	const r = macGlyph
	ts := look.TextScale()
	cy := g.macHomeMid()
	num := func(s string, x float32, ink rl.Color) { g.Digits(s, x, cy-macDigits*ts/2, macDigits, ink) }

	gear := g.macGearRect()
	_, x, starsX := g.macHomeRow()

	// the stars
	stars := fmt.Sprint(g.Progress.Stars)
	drawStarOf(starsX+r, cy, r, p.Stars)
	num(stars, starsX+2*r+12, look.Ink)

	// the streak, from x
	days := fmt.Sprint(p.StreakDays)
	// the day's goal: a glow behind the flame in the flame's own colours,
	// the stronger the nearer the goal, full when it is reached; on a day
	// of catching up, the goal that repairs the streak
	goal := max(dailyGoal, p.RepairGoal(dailyGoal))
	if done := float32(min(p.GoalDone, goal)) / float32(goal); done > 0 {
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

// macStarPos is where the star of the status was last drawn: where won
// stars fly. The status row itself is in exercise_mac.go.
var macStarPos rl.Vector2
