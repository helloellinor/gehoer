package menus

import (
	"fmt"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The Mac's home screen has the same row as the game, with no bubbles, on
// the name's row, at the right: the gear, the streak (the flame, the
// days, the day's goal as a glow behind it), the stars.

// The Mac's status: one row on the title's row, at the right, with no
// boxes; every glyph (the level's balls, the lives, the note of the
// score, the cards of a lesson, the star) the same size, every number
// the same size, the same gap between them all. The game's status row
// (game's exercise_mac.go) has the same sizes.
const (
	// MacGlyph is the radius of every glyph.
	MacGlyph = 14
	// MacDigits is every number's size: a minor ninth, 29.7.
	MacDigits = MacGlyph * look.MinorNinth
	// MacGap is the gap: a whole tone more, 33.3.
	MacGap = MacDigits * look.WholeTone
)

// macHomeMid is the middle of that row: the staff's middle line, the H
// line, where the glyphs and numbers have their middles.
func (p *Home) macHomeMid() float32 {
	_, nameTop := p.header()
	return nameTop + p.GehorAbove(kit.GehorSize()) -
		2*p.GehorSpace(kit.GehorSize())
}

// macHomeRow is where the row's parts begin, left to right: the gear,
// first, nearest the name's staff (Sak 230), the streak, the stars,
// whose number ends at the margin.
func (p *Home) macHomeRow() (gear, streak, stars float32) {
	const r = MacGlyph
	prog := p.Progress
	part := func(n int) float32 {
		return 2*r + 12 + p.WidthIn(p.DigitFont, fmt.Sprint(n),
			MacDigits)
	}
	stars = look.ScreenWidth - look.Margin - part(prog.Stars)
	streak = stars - MacGap - part(prog.StreakDays)
	gear = streak - MacGap - 2*r
	return
}

// macGearRect is the gear's place at the left end of the row: what is
// clicked.
func (p *Home) macGearRect() rl.Rectangle {
	const r = MacGlyph
	side := float32(2*r + 16)
	x, _, _ := p.macHomeRow()
	return rl.NewRectangle(x-8, p.macHomeMid()-side/2, side, side)
}

// drawMacHomeStatus draws that row: the stars, the streak and the gear.
func (p *Home) drawMacHomeStatus() {
	prog := p.Progress
	prog.RollDay()
	const r = MacGlyph
	ts := look.TextScale()
	cy := p.macHomeMid()
	num := func(s string, x float32, ink rl.Color) {
		p.Digits(s, x, cy-MacDigits*ts/2, MacDigits, ink)
	}

	gear := p.macGearRect()
	_, x, starsX := p.macHomeRow()

	// the stars
	stars := fmt.Sprint(p.Progress.Stars)
	DrawStarOf(starsX+r, cy, r, prog.Stars)
	num(stars, starsX+2*r+12, look.Ink)

	// the streak, from x
	days := fmt.Sprint(prog.StreakDays)
	// the day's goal: a glow behind the flame in the flame's own colours,
	// the stronger the nearer the goal, full when it is reached; on a day
	// of catching up, the goal that repairs the streak
	goal := max(p.DailyGoal, prog.RepairGoal(p.DailyGoal))
	if done := float32(min(prog.GoalDone, goal)) / float32(goal); done > 0 {
		glow := look.Mix(FlameColour, FlameCoreColour, 0.5)
		clear := glow
		glow.A, clear.A = uint8(150*done), 0
		rl.DrawCircleGradient(int32(x+r), int32(cy), 2.4*r, glow, clear)
	}
	material.DrawSugar(x+r, cy, r, material.SugarKey{Colour: FlameColour,
		Filled: prog.PlayedToday(), Flame: true}, rl.White)
	if prog.PlayedToday() {
		material.DrawSugar(x+r, cy, r,
			material.SugarKey{Colour: FlameCoreColour, Filled: true,
				Flame: true, Core: true}, rl.White)
	}
	ink := look.Ink
	num(days, x+2*r+12, ink)

	// the gear: a glyph to press, blue under the pointer
	// in the name's satin metal (the game's satin.go) when at rest
	key := material.SugarKey{Filled: true, Gear: true,
		Satin: material.HomeMetal}
	if rl.CheckCollisionPointRec(look.MousePos(), gear) {
		key = material.SugarKey{Colour: look.Blue, Filled: true,
			Gear: true}
	}
	material.DrawSugar(gear.X+gear.Width/2, cy, float32(r), key, rl.White)
}

// macHomeStatusLeft is where the home screen's status row begins.
func (p *Home) macHomeStatusLeft() float32 {
	if p.newerAvailable() {
		// the newer version's button ends the row
		return p.newerButton().Rect.X
	}
	return p.macStatusRowLeft()
}

// macStatusRowLeft is the left end of the row: the gear's.
func (p *Home) macStatusRowLeft() float32 {
	x, _, _ := p.macHomeRow()
	return x
}
